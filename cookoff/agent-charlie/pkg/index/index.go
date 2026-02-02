// ABOUTME: In-memory index of markdown notes, maintaining file metadata, forward links,
// ABOUTME: backlinks, and tags. Built by scanning a workdir and re-parsing on file changes.
package index

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Note represents a single markdown file in the index.
type Note struct {
	// RelPath is the path relative to the workdir root (e.g., "folder/note.md")
	RelPath string
	// Title is extracted from the first H1 heading
	Title string
	// Content is the raw markdown content
	Content string
	// Links contains the targets of all [[wiki-links]] in this note
	Links []string
	// Tags contains all #tags found in this note
	Tags []string
	// ModTime is the last modification time of the file
	ModTime time.Time
}

// Index maintains the in-memory state of all notes in a workdir.
type Index struct {
	mu       sync.RWMutex
	root     string
	notes    map[string]*Note // keyed by RelPath
	backlinks map[string][]string // target -> list of source RelPaths
	tagIndex map[string][]string // tag -> list of RelPaths
}

// New creates a new empty Index rooted at the given directory.
func New(root string) *Index {
	return &Index{
		root:      root,
		notes:     make(map[string]*Note),
		backlinks: make(map[string][]string),
		tagIndex:  make(map[string][]string),
	}
}

// Root returns the workdir root path.
func (idx *Index) Root() string {
	return idx.root
}

// Build walks the workdir and indexes all markdown files.
func (idx *Index) Build() error {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	idx.notes = make(map[string]*Note)

	err := filepath.Walk(idx.root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // skip errors, keep walking
		}
		if info.IsDir() {
			// Skip hidden directories
			if strings.HasPrefix(info.Name(), ".") && info.Name() != "." {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(info.Name(), ".md") {
			return nil
		}

		relPath, err := filepath.Rel(idx.root, path)
		if err != nil {
			return nil
		}

		if err := idx.indexFile(relPath, info.ModTime()); err != nil {
			return nil // skip individual file errors
		}

		return nil
	})

	if err != nil {
		return err
	}

	idx.rebuildDerivedIndices()
	return nil
}

// UpdateFile re-indexes a single file. Call when the file has changed.
func (idx *Index) UpdateFile(relPath string) error {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	absPath := filepath.Join(idx.root, relPath)
	info, err := os.Stat(absPath)
	if err != nil {
		if os.IsNotExist(err) {
			delete(idx.notes, relPath)
			idx.rebuildDerivedIndices()
			return nil
		}
		return err
	}

	if err := idx.indexFile(relPath, info.ModTime()); err != nil {
		return err
	}

	idx.rebuildDerivedIndices()
	return nil
}

// RemoveFile removes a file from the index.
func (idx *Index) RemoveFile(relPath string) {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	delete(idx.notes, relPath)
	idx.rebuildDerivedIndices()
}

// GetNote returns the note at the given relative path.
func (idx *Index) GetNote(relPath string) *Note {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	return idx.notes[relPath]
}

// AllNotes returns all indexed notes sorted by path.
func (idx *Index) AllNotes() []*Note {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	notes := make([]*Note, 0, len(idx.notes))
	for _, n := range idx.notes {
		notes = append(notes, n)
	}
	return notes
}

// AllPaths returns all indexed relative paths.
func (idx *Index) AllPaths() []string {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	paths := make([]string, 0, len(idx.notes))
	for p := range idx.notes {
		paths = append(paths, p)
	}
	return paths
}

// Backlinks returns the list of notes that link to the given target.
// The target can be a relative path (with or without .md extension).
func (idx *Index) Backlinks(target string) []string {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	// Normalize: try both with and without .md
	normalized := normalizeLinkTarget(target)
	if links, ok := idx.backlinks[normalized]; ok {
		return links
	}
	return nil
}

// NotesWithTag returns all note paths that have the given tag.
func (idx *Index) NotesWithTag(tag string) []string {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	tag = strings.ToLower(tag)
	if paths, ok := idx.tagIndex[tag]; ok {
		return paths
	}
	return nil
}

// AllTags returns all unique tags across all notes.
func (idx *Index) AllTags() []string {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	tags := make([]string, 0, len(idx.tagIndex))
	for tag := range idx.tagIndex {
		tags = append(tags, tag)
	}
	return tags
}

// ResolveLink resolves a wiki-link target to a relative path in the index.
// It tries exact match, then appending .md, then searching by filename.
func (idx *Index) ResolveLink(target string) (string, bool) {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	return idx.resolveLink(target)
}

func (idx *Index) resolveLink(target string) (string, bool) {
	// Try exact match
	if _, ok := idx.notes[target]; ok {
		return target, true
	}

	// Try with .md extension
	withMd := target + ".md"
	if _, ok := idx.notes[withMd]; ok {
		return withMd, true
	}

	// Try matching just the filename
	baseName := filepath.Base(target)
	if !strings.HasSuffix(baseName, ".md") {
		baseName += ".md"
	}
	for path := range idx.notes {
		if filepath.Base(path) == baseName {
			return path, true
		}
	}

	return "", false
}

// indexFile reads and parses a single file into the index.
func (idx *Index) indexFile(relPath string, modTime time.Time) error {
	absPath := filepath.Join(idx.root, relPath)
	data, err := os.ReadFile(absPath)
	if err != nil {
		return err
	}

	content := string(data)
	note := &Note{
		RelPath: relPath,
		Title:   ParseTitle(content),
		Content: content,
		Links:   ParseLinks(content),
		Tags:    ParseTags(content),
		ModTime: modTime,
	}

	idx.notes[relPath] = note
	return nil
}

// rebuildDerivedIndices rebuilds the backlinks and tag indices from scratch.
func (idx *Index) rebuildDerivedIndices() {
	idx.backlinks = make(map[string][]string)
	idx.tagIndex = make(map[string][]string)

	for _, note := range idx.notes {
		// Build backlinks
		for _, link := range note.Links {
			normalized := normalizeLinkTarget(link)
			idx.backlinks[normalized] = append(idx.backlinks[normalized], note.RelPath)
		}

		// Build tag index
		for _, tag := range note.Tags {
			idx.tagIndex[tag] = append(idx.tagIndex[tag], note.RelPath)
		}
	}
}

// normalizeLinkTarget normalizes a wiki-link target for consistent lookup.
func normalizeLinkTarget(target string) string {
	// Ensure .md extension for consistency
	if !strings.HasSuffix(target, ".md") {
		return target + ".md"
	}
	return target
}
