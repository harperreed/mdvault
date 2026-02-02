// ABOUTME: In-memory index that maintains the file tree, backlink graph, and tag index.
// ABOUTME: Provides fast lookup of notes, backlinks, and tag filtering with RWMutex safety.
package index

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/harperreed/mdvault/internal/domain"
	"github.com/harperreed/mdvault/internal/parser"
)

// Index is the in-memory index of all notes in the workdir.
type Index struct {
	mu        sync.RWMutex
	notes     map[string]*domain.Note    // path -> note
	backlinks map[string]map[string]bool // target path -> set of source paths
	tags      map[string]map[string]bool // tag -> set of paths
	workdir   string
}

// New creates a new empty Index rooted at the given workdir.
func New(workdir string) *Index {
	return &Index{
		notes:     make(map[string]*domain.Note),
		backlinks: make(map[string]map[string]bool),
		tags:      make(map[string]map[string]bool),
		workdir:   workdir,
	}
}

// Add inserts or updates a note in the index.
func (idx *Index) Add(note *domain.Note) {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	// Remove old backlinks and tags if note already exists
	if old, exists := idx.notes[note.Path]; exists {
		idx.removeLinksLocked(old)
		idx.removeTagsLocked(old)
	}

	idx.notes[note.Path] = note

	// Add backlinks: for each outgoing link, register this note as a backlink source
	for _, link := range note.OutgoingLinks {
		target := idx.resolveLink(note.Path, link.Target)
		if idx.backlinks[target] == nil {
			idx.backlinks[target] = make(map[string]bool)
		}
		idx.backlinks[target][note.Path] = true
	}

	// Add tags
	for _, tag := range note.Tags {
		if idx.tags[tag] == nil {
			idx.tags[tag] = make(map[string]bool)
		}
		idx.tags[tag][note.Path] = true
	}
}

// Remove removes a note from the index.
func (idx *Index) Remove(path string) {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	note, exists := idx.notes[path]
	if !exists {
		return
	}

	idx.removeLinksLocked(note)
	idx.removeTagsLocked(note)
	delete(idx.notes, path)

	// Also remove any backlinks pointing TO this note
	delete(idx.backlinks, path)
}

// Get retrieves a note by its path.
func (idx *Index) Get(path string) (*domain.Note, bool) {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	note, ok := idx.notes[path]
	return note, ok
}

// ListAll returns all notes sorted by path.
func (idx *Index) ListAll() []*domain.Note {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	notes := make([]*domain.Note, 0, len(idx.notes))
	for _, note := range idx.notes {
		notes = append(notes, note)
	}
	sort.Slice(notes, func(i, j int) bool {
		return notes[i].Path < notes[j].Path
	})
	return notes
}

// AllPaths returns all note paths sorted alphabetically.
func (idx *Index) AllPaths() []string {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	paths := make([]string, 0, len(idx.notes))
	for path := range idx.notes {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths
}

// BacklinksFor returns the paths of notes that link to the given path.
func (idx *Index) BacklinksFor(path string) []string {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	sources, ok := idx.backlinks[path]
	if !ok {
		return nil
	}

	result := make([]string, 0, len(sources))
	for source := range sources {
		result = append(result, source)
	}
	sort.Strings(result)
	return result
}

// NotesWithTag returns all notes that have the given tag.
func (idx *Index) NotesWithTag(tag string) []*domain.Note {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	paths, ok := idx.tags[tag]
	if !ok {
		return nil
	}

	notes := make([]*domain.Note, 0, len(paths))
	for path := range paths {
		if note, exists := idx.notes[path]; exists {
			notes = append(notes, note)
		}
	}
	sort.Slice(notes, func(i, j int) bool {
		return notes[i].Path < notes[j].Path
	})
	return notes
}

// PathsWithTag returns paths of all notes that have the given tag.
func (idx *Index) PathsWithTag(tag string) []string {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	paths, ok := idx.tags[tag]
	if !ok {
		return nil
	}

	result := make([]string, 0, len(paths))
	for path := range paths {
		result = append(result, path)
	}
	sort.Strings(result)
	return result
}

// AllTags returns all unique tags in the index, sorted alphabetically.
func (idx *Index) AllTags() []string {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	tags := make([]string, 0, len(idx.tags))
	for tag, paths := range idx.tags {
		if len(paths) > 0 {
			tags = append(tags, tag)
		}
	}
	sort.Strings(tags)
	return tags
}

// FileTree builds a hierarchical file tree from all indexed notes.
func (idx *Index) FileTree() *domain.FileNode {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	root := &domain.FileNode{
		Name:  filepath.Base(idx.workdir),
		Path:  "",
		IsDir: true,
	}

	for path := range idx.notes {
		idx.insertIntoTree(root, path)
	}

	sortTree(root)
	return root
}

// Workdir returns the workdir path this index is rooted at.
func (idx *Index) Workdir() string {
	return idx.workdir
}

// ScanWorkdir reads all markdown files in the workdir and adds them to the index.
func (idx *Index) ScanWorkdir() error {
	return filepath.Walk(idx.workdir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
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

		relPath, err := filepath.Rel(idx.workdir, path)
		if err != nil {
			return err
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		note := parser.NoteFromFile(relPath, string(content))
		note.ModTime = info.ModTime()
		idx.Add(note)
		return nil
	})
}

// UpdateFile re-reads and re-indexes a single file by relative path.
func (idx *Index) UpdateFile(relPath string) error {
	absPath := filepath.Join(idx.workdir, relPath)
	info, err := os.Stat(absPath)
	if err != nil {
		if os.IsNotExist(err) {
			idx.Remove(relPath)
			return nil
		}
		return err
	}

	content, err := os.ReadFile(absPath)
	if err != nil {
		return err
	}

	note := parser.NoteFromFile(relPath, string(content))
	note.ModTime = info.ModTime()
	idx.Add(note)
	return nil
}

// NoteCount returns the number of indexed notes.
func (idx *Index) NoteCount() int {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	return len(idx.notes)
}

// removeLinksLocked removes backlink entries for the given note (caller must hold lock).
func (idx *Index) removeLinksLocked(note *domain.Note) {
	for _, link := range note.OutgoingLinks {
		target := idx.resolveLink(note.Path, link.Target)
		if sources, ok := idx.backlinks[target]; ok {
			delete(sources, note.Path)
			if len(sources) == 0 {
				delete(idx.backlinks, target)
			}
		}
	}
}

// removeTagsLocked removes tag entries for the given note (caller must hold lock).
func (idx *Index) removeTagsLocked(note *domain.Note) {
	for _, tag := range note.Tags {
		if paths, ok := idx.tags[tag]; ok {
			delete(paths, note.Path)
			if len(paths) == 0 {
				delete(idx.tags, tag)
			}
		}
	}
}

// resolveLink resolves a link target relative to the source note's directory.
func (idx *Index) resolveLink(sourcePath, target string) string {
	// If the target has no directory component, resolve relative to source's dir
	if !strings.Contains(target, "/") {
		dir := filepath.Dir(sourcePath)
		if dir == "." {
			return target
		}
		return filepath.Join(dir, target)
	}
	return target
}

// insertIntoTree inserts a file path into the tree structure.
func (idx *Index) insertIntoTree(root *domain.FileNode, path string) {
	parts := strings.Split(path, string(filepath.Separator))
	current := root

	for i, part := range parts {
		isLast := i == len(parts)-1

		// Find existing child
		var child *domain.FileNode
		for _, c := range current.Children {
			if c.Name == part {
				child = c
				break
			}
		}

		if child == nil {
			child = &domain.FileNode{
				Name:  part,
				Path:  strings.Join(parts[:i+1], string(filepath.Separator)),
				IsDir: !isLast,
			}
			current.Children = append(current.Children, child)
		}

		current = child
	}
}

// sortTree sorts the children of each node: directories first, then alphabetical.
func sortTree(node *domain.FileNode) {
	sort.Slice(node.Children, func(i, j int) bool {
		if node.Children[i].IsDir != node.Children[j].IsDir {
			return node.Children[i].IsDir
		}
		return node.Children[i].Name < node.Children[j].Name
	})
	for _, child := range node.Children {
		if child.IsDir {
			sortTree(child)
		}
	}
}
