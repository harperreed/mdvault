// ABOUTME: In-memory index for markdown files. Parses [[wiki-links]] and #tags,
// ABOUTME: builds a backlink graph, and maintains the file tree structure.
package main

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
)

var (
	wikiLinkRe = regexp.MustCompile(`\[\[([^\]]+)\]\]`)
	tagRe      = regexp.MustCompile(`(?:^|\s)#([a-zA-Z][a-zA-Z0-9_/-]*)`)
)

// Note represents a parsed markdown file in the index
type Note struct {
	RelPath   string   // relative path from workdir root
	Title     string   // first H1 or filename
	Content   string   // raw markdown content
	Links     []string // outgoing [[wiki-links]] (resolved to rel paths)
	Tags      []string // #tags found in content
	Permanode string   // perkeep permanode ref (if synced)
}

// Index is the in-memory state of all notes
type Index struct {
	mu        sync.RWMutex
	notes     map[string]*Note // key: relative path
	backlinks map[string][]string // key: target relpath, value: source relpaths
	workdir   string
}

func NewIndex(workdir string) *Index {
	return &Index{
		notes:     make(map[string]*Note),
		backlinks: make(map[string][]string),
		workdir:   workdir,
	}
}

// BuildFromDisk scans the workdir and indexes all .md files
func (idx *Index) BuildFromDisk() error {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	idx.notes = make(map[string]*Note)
	idx.backlinks = make(map[string][]string)

	err := filepath.Walk(idx.workdir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // skip errors
		}
		if info.IsDir() {
			if strings.HasPrefix(info.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".md") {
			return nil
		}

		relPath, _ := filepath.Rel(idx.workdir, path)
		content, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		note := parseNote(relPath, string(content))
		idx.notes[relPath] = note
		return nil
	})
	if err != nil {
		return err
	}

	idx.rebuildBacklinks()
	return nil
}

// UpdateNote re-indexes a single file
func (idx *Index) UpdateNote(relPath string) error {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	absPath := filepath.Join(idx.workdir, relPath)
	content, err := os.ReadFile(absPath)
	if err != nil {
		// File deleted
		delete(idx.notes, relPath)
		idx.rebuildBacklinks()
		return nil
	}

	note := parseNote(relPath, string(content))
	// Preserve permanode ref if we had one
	if old, ok := idx.notes[relPath]; ok {
		note.Permanode = old.Permanode
	}
	idx.notes[relPath] = note
	idx.rebuildBacklinks()
	return nil
}

// RemoveNote removes a note from the index
func (idx *Index) RemoveNote(relPath string) {
	idx.mu.Lock()
	defer idx.mu.Unlock()
	delete(idx.notes, relPath)
	idx.rebuildBacklinks()
}

// GetNote returns a note by relative path
func (idx *Index) GetNote(relPath string) *Note {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	return idx.notes[relPath]
}

// GetBacklinks returns all notes that link to the given path
func (idx *Index) GetBacklinks(relPath string) []string {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	return idx.backlinks[relPath]
}

// AllNotes returns all indexed notes
func (idx *Index) AllNotes() []*Note {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	notes := make([]*Note, 0, len(idx.notes))
	for _, n := range idx.notes {
		notes = append(notes, n)
	}
	sort.Slice(notes, func(i, j int) bool {
		return notes[i].RelPath < notes[j].RelPath
	})
	return notes
}

// AllTags returns all unique tags across all notes
func (idx *Index) AllTags() []string {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	tagSet := make(map[string]bool)
	for _, n := range idx.notes {
		for _, t := range n.Tags {
			tagSet[t] = true
		}
	}
	tags := make([]string, 0, len(tagSet))
	for t := range tagSet {
		tags = append(tags, t)
	}
	sort.Strings(tags)
	return tags
}

// NotesWithTag returns all notes containing the given tag
func (idx *Index) NotesWithTag(tag string) []*Note {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	var result []*Note
	for _, n := range idx.notes {
		for _, t := range n.Tags {
			if t == tag {
				result = append(result, n)
				break
			}
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].RelPath < result[j].RelPath
	})
	return result
}

// ResolveWikiLink resolves a [[link]] to a relative file path
func (idx *Index) ResolveWikiLink(link string) string {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	// Try exact match with .md extension
	candidate := link
	if !strings.HasSuffix(candidate, ".md") {
		candidate += ".md"
	}
	if _, ok := idx.notes[candidate]; ok {
		return candidate
	}

	// Try matching just the filename
	for relPath := range idx.notes {
		base := strings.TrimSuffix(filepath.Base(relPath), ".md")
		if strings.EqualFold(base, link) {
			return relPath
		}
	}

	return candidate // return best guess even if not found
}

// FileTree returns the hierarchical tree structure for the TUI
func (idx *Index) FileTree() []TreeNode {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	return buildTree(idx.notes)
}

// TreeNode represents a file or directory in the tree
type TreeNode struct {
	Name     string
	RelPath  string // empty for directories
	IsDir    bool
	Children []TreeNode
	Expanded bool
}

func buildTree(notes map[string]*Note) []TreeNode {
	// Collect all paths and build tree
	dirs := make(map[string]bool)
	for relPath := range notes {
		dir := filepath.Dir(relPath)
		for dir != "." && dir != "" {
			dirs[dir] = true
			dir = filepath.Dir(dir)
		}
	}

	// Build root-level nodes
	root := make(map[string]*TreeNode)
	var rootOrder []string

	for relPath := range notes {
		parts := strings.Split(relPath, string(filepath.Separator))
		if len(parts) == 1 {
			// Root-level file
			if _, ok := root[relPath]; !ok {
				rootOrder = append(rootOrder, relPath)
			}
			root[relPath] = &TreeNode{
				Name:    parts[0],
				RelPath: relPath,
			}
		} else {
			// Nested — ensure directory exists
			dirName := parts[0]
			if _, ok := root[dirName]; !ok {
				rootOrder = append(rootOrder, dirName)
				root[dirName] = &TreeNode{
					Name:     dirName,
					IsDir:    true,
					Expanded: true,
				}
			}
		}
	}

	// Add children to directories
	for relPath := range notes {
		parts := strings.Split(relPath, string(filepath.Separator))
		if len(parts) > 1 {
			dirName := parts[0]
			node := root[dirName]
			node.Children = append(node.Children, TreeNode{
				Name:    strings.Join(parts[1:], "/"),
				RelPath: relPath,
			})
		}
	}

	// Sort
	sort.Strings(rootOrder)
	result := make([]TreeNode, 0, len(rootOrder))
	for _, name := range rootOrder {
		node := root[name]
		sort.Slice(node.Children, func(i, j int) bool {
			return node.Children[i].Name < node.Children[j].Name
		})
		result = append(result, *node)
	}
	return result
}

// parseNote extracts metadata from markdown content
func parseNote(relPath, content string) *Note {
	return &Note{
		RelPath: relPath,
		Title:   extractTitle(relPath, content),
		Content: content,
		Links:   extractWikiLinks(content),
		Tags:    extractTags(content),
	}
}

func extractTitle(relPath, content string) string {
	// Look for first H1
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "# ") {
			return strings.TrimPrefix(line, "# ")
		}
	}
	// Fall back to filename without extension
	return strings.TrimSuffix(filepath.Base(relPath), ".md")
}

// ExtractWikiLinks parses [[wiki-links]] from content (exported for testing)
func ExtractWikiLinks(content string) []string {
	return extractWikiLinks(content)
}

func extractWikiLinks(content string) []string {
	matches := wikiLinkRe.FindAllStringSubmatch(content, -1)
	var links []string
	seen := make(map[string]bool)
	for _, m := range matches {
		link := strings.TrimSpace(m[1])
		if !seen[link] {
			links = append(links, link)
			seen[link] = true
		}
	}
	return links
}

// ExtractTags parses #tags from content (exported for testing)
func ExtractTags(content string) []string {
	return extractTags(content)
}

func extractTags(content string) []string {
	matches := tagRe.FindAllStringSubmatch(content, -1)
	var tags []string
	seen := make(map[string]bool)
	for _, m := range matches {
		tag := m[1]
		if !seen[tag] {
			tags = append(tags, tag)
			seen[tag] = true
		}
	}
	return tags
}

func (idx *Index) rebuildBacklinks() {
	idx.backlinks = make(map[string][]string)
	for srcPath, note := range idx.notes {
		for _, link := range note.Links {
			target := idx.resolveLink(link)
			idx.backlinks[target] = append(idx.backlinks[target], srcPath)
		}
	}
	// Sort backlinks for deterministic output
	for k := range idx.backlinks {
		sort.Strings(idx.backlinks[k])
	}
}

func (idx *Index) resolveLink(link string) string {
	candidate := link
	if !strings.HasSuffix(candidate, ".md") {
		candidate += ".md"
	}
	if _, ok := idx.notes[candidate]; ok {
		return candidate
	}
	for relPath := range idx.notes {
		base := strings.TrimSuffix(filepath.Base(relPath), ".md")
		if strings.EqualFold(base, link) {
			return relPath
		}
	}
	return candidate
}
