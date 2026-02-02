// ABOUTME: File tree component for the TUI left panel, displaying a navigable
// ABOUTME: hierarchical view of markdown files with folder collapse/expand.
package tui

import (
	"path/filepath"
	"sort"
	"strings"
)

// TreeNode represents a file or folder in the file tree.
type TreeNode struct {
	Name     string
	RelPath  string
	IsDir    bool
	Children []*TreeNode
	Expanded bool
	Depth    int
}

// FileTree manages the hierarchical file tree state.
type FileTree struct {
	root     *TreeNode
	flat     []*TreeNode // flattened visible items for rendering
	cursor   int
	offset   int // scroll offset
	height   int // visible height
}

// NewFileTree creates a new FileTree from a list of relative paths.
func NewFileTree(paths []string) *FileTree {
	ft := &FileTree{
		root: &TreeNode{
			Name:     "",
			IsDir:    true,
			Expanded: true,
			Depth:    -1,
		},
		height: 20,
	}

	ft.buildTree(paths)
	ft.flatten()

	return ft
}

// SetHeight sets the visible height for scrolling.
func (ft *FileTree) SetHeight(h int) {
	ft.height = h
	ft.ensureVisible()
}

// Cursor returns the current cursor position.
func (ft *FileTree) Cursor() int {
	return ft.cursor
}

// SelectedPath returns the relative path of the currently selected item.
func (ft *FileTree) SelectedPath() string {
	if ft.cursor >= 0 && ft.cursor < len(ft.flat) {
		return ft.flat[ft.cursor].RelPath
	}
	return ""
}

// SelectedNode returns the currently selected tree node.
func (ft *FileTree) SelectedNode() *TreeNode {
	if ft.cursor >= 0 && ft.cursor < len(ft.flat) {
		return ft.flat[ft.cursor]
	}
	return nil
}

// MoveUp moves the cursor up one item.
func (ft *FileTree) MoveUp() {
	if ft.cursor > 0 {
		ft.cursor--
		ft.ensureVisible()
	}
}

// MoveDown moves the cursor down one item.
func (ft *FileTree) MoveDown() {
	if ft.cursor < len(ft.flat)-1 {
		ft.cursor++
		ft.ensureVisible()
	}
}

// Toggle expands or collapses the selected directory.
func (ft *FileTree) Toggle() {
	if ft.cursor >= 0 && ft.cursor < len(ft.flat) {
		node := ft.flat[ft.cursor]
		if node.IsDir {
			node.Expanded = !node.Expanded
			ft.flatten()
		}
	}
}

// SelectByPath moves the cursor to the given relative path.
func (ft *FileTree) SelectByPath(relPath string) bool {
	for i, node := range ft.flat {
		if node.RelPath == relPath {
			ft.cursor = i
			ft.ensureVisible()
			return true
		}
	}
	return false
}

// Update rebuilds the tree with new paths, preserving expansion state.
func (ft *FileTree) Update(paths []string) {
	// Save expansion state
	expanded := make(map[string]bool)
	ft.walkTree(ft.root, func(n *TreeNode) {
		if n.IsDir && n.Expanded {
			expanded[n.RelPath] = true
		}
	})

	selectedPath := ft.SelectedPath()

	ft.buildTree(paths)

	// Restore expansion state
	ft.walkTree(ft.root, func(n *TreeNode) {
		if n.IsDir {
			if _, ok := expanded[n.RelPath]; ok {
				n.Expanded = true
			}
		}
	})

	ft.flatten()

	// Try to restore cursor position
	if selectedPath != "" {
		ft.SelectByPath(selectedPath)
	}
}

// VisibleItems returns the currently visible slice of tree nodes for rendering.
func (ft *FileTree) VisibleItems() []*TreeNode {
	if len(ft.flat) == 0 {
		return nil
	}

	end := ft.offset + ft.height
	if end > len(ft.flat) {
		end = len(ft.flat)
	}
	if ft.offset >= len(ft.flat) {
		return nil
	}

	return ft.flat[ft.offset:end]
}

// Render returns the string representation of the file tree.
func (ft *FileTree) Render(width int) string {
	var sb strings.Builder
	items := ft.VisibleItems()

	for i, node := range items {
		globalIdx := ft.offset + i
		line := ft.renderNode(node, width)

		if globalIdx == ft.cursor {
			line = selectedItemStyle.Width(width).Render(line)
		}

		sb.WriteString(line)
		if i < len(items)-1 {
			sb.WriteString("\n")
		}
	}

	return sb.String()
}

func (ft *FileTree) renderNode(node *TreeNode, width int) string {
	indent := strings.Repeat("  ", node.Depth)
	var prefix, name string

	if node.IsDir {
		if node.Expanded {
			prefix = "▼ "
		} else {
			prefix = "▶ "
		}
		name = folderStyle.Render(node.Name + "/")
	} else {
		prefix = "  "
		name = node.Name
	}

	line := indent + prefix + name

	// Truncate if too long
	if len(line) > width && width > 3 {
		line = line[:width-3] + "..."
	}

	return line
}

func (ft *FileTree) buildTree(paths []string) {
	ft.root = &TreeNode{
		Name:     "",
		IsDir:    true,
		Expanded: true,
		Depth:    -1,
	}

	sort.Strings(paths)

	for _, p := range paths {
		parts := strings.Split(p, string(filepath.Separator))
		ft.insertPath(ft.root, parts, p, 0)
	}
}

func (ft *FileTree) insertPath(parent *TreeNode, parts []string, fullPath string, depth int) {
	if len(parts) == 0 {
		return
	}

	name := parts[0]
	isLeaf := len(parts) == 1

	// Find existing child
	var child *TreeNode
	for _, c := range parent.Children {
		if c.Name == name && c.IsDir == !isLeaf {
			child = c
			break
		}
	}

	if child == nil {
		child = &TreeNode{
			Name:     name,
			IsDir:    !isLeaf,
			Expanded: true,
			Depth:    depth,
		}
		if isLeaf {
			child.RelPath = fullPath
		} else {
			// Build dir RelPath
			child.RelPath = strings.Join(parts[:1], string(filepath.Separator))
			if depth > 0 {
				parentPath := ""
				cur := parent
				pathParts := []string{}
				for cur != nil && cur.Name != "" {
					pathParts = append([]string{cur.Name}, pathParts...)
					cur = nil // We don't track parent refs, use fullPath
				}
				if parentPath != "" {
					child.RelPath = parentPath + string(filepath.Separator) + name
				}
			}
			// Use the directory portion of the full path
			dirPath := strings.Join(strings.Split(fullPath, string(filepath.Separator))[:depth+1], string(filepath.Separator))
			child.RelPath = dirPath
		}
		parent.Children = append(parent.Children, child)
	}

	if !isLeaf {
		ft.insertPath(child, parts[1:], fullPath, depth+1)
	}
}

func (ft *FileTree) flatten() {
	ft.flat = nil
	ft.flattenNode(ft.root)

	if ft.cursor >= len(ft.flat) {
		ft.cursor = len(ft.flat) - 1
	}
	if ft.cursor < 0 && len(ft.flat) > 0 {
		ft.cursor = 0
	}
}

func (ft *FileTree) flattenNode(node *TreeNode) {
	if node != ft.root {
		ft.flat = append(ft.flat, node)
	}

	if node.IsDir && node.Expanded {
		// Sort children: dirs first, then files
		dirs := make([]*TreeNode, 0)
		files := make([]*TreeNode, 0)
		for _, c := range node.Children {
			if c.IsDir {
				dirs = append(dirs, c)
			} else {
				files = append(files, c)
			}
		}

		for _, d := range dirs {
			ft.flattenNode(d)
		}
		for _, f := range files {
			ft.flattenNode(f)
		}
	}
}

func (ft *FileTree) ensureVisible() {
	if ft.cursor < ft.offset {
		ft.offset = ft.cursor
	}
	if ft.cursor >= ft.offset+ft.height {
		ft.offset = ft.cursor - ft.height + 1
	}
}

func (ft *FileTree) walkTree(node *TreeNode, fn func(*TreeNode)) {
	fn(node)
	for _, child := range node.Children {
		ft.walkTree(child, fn)
	}
}
