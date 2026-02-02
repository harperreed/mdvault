// ABOUTME: Unit tests for the file tree component, covering tree construction from paths,
// ABOUTME: navigation, folder expand/collapse, and path selection.
package tui

import (
	"testing"
)

func TestNewFileTree(t *testing.T) {
	paths := []string{
		"hello.md",
		"world.md",
		"folder/nested.md",
		"folder/other.md",
		"deep/sub/file.md",
	}

	ft := NewFileTree(paths)

	// Should have items in the flat list
	if len(ft.flat) == 0 {
		t.Fatal("FileTree flat list is empty")
	}

	// Cursor should start at 0
	if ft.Cursor() != 0 {
		t.Errorf("Initial cursor = %d, want 0", ft.Cursor())
	}
}

func TestFileTreeNavigation(t *testing.T) {
	paths := []string{
		"a.md",
		"b.md",
		"c.md",
	}

	ft := NewFileTree(paths)

	// Move down
	ft.MoveDown()
	if ft.Cursor() != 1 {
		t.Errorf("After MoveDown, cursor = %d, want 1", ft.Cursor())
	}

	ft.MoveDown()
	if ft.Cursor() != 2 {
		t.Errorf("After 2x MoveDown, cursor = %d, want 2", ft.Cursor())
	}

	// Can't move past end
	ft.MoveDown()
	if ft.Cursor() != 2 {
		t.Errorf("Past end, cursor = %d, want 2", ft.Cursor())
	}

	// Move up
	ft.MoveUp()
	if ft.Cursor() != 1 {
		t.Errorf("After MoveUp, cursor = %d, want 1", ft.Cursor())
	}

	// Can't move past start
	ft.MoveUp()
	ft.MoveUp()
	if ft.Cursor() != 0 {
		t.Errorf("Past start, cursor = %d, want 0", ft.Cursor())
	}
}

func TestFileTreeFolderToggle(t *testing.T) {
	paths := []string{
		"folder/a.md",
		"folder/b.md",
		"root.md",
	}

	ft := NewFileTree(paths)

	// First item should be the folder
	node := ft.SelectedNode()
	if node == nil {
		t.Fatal("SelectedNode is nil")
	}
	if !node.IsDir {
		t.Error("First node should be a directory")
	}
	if node.Name != "folder" {
		t.Errorf("First node name = %q, want folder", node.Name)
	}

	// Count items with folder expanded
	expandedCount := len(ft.flat)

	// Collapse folder
	ft.Toggle()
	collapsedCount := len(ft.flat)

	if collapsedCount >= expandedCount {
		t.Errorf("After collapse, items = %d, should be less than %d", collapsedCount, expandedCount)
	}

	// Expand again
	ft.Toggle()
	if len(ft.flat) != expandedCount {
		t.Errorf("After re-expand, items = %d, want %d", len(ft.flat), expandedCount)
	}
}

func TestFileTreeSelectByPath(t *testing.T) {
	paths := []string{
		"a.md",
		"b.md",
		"folder/c.md",
	}

	ft := NewFileTree(paths)

	found := ft.SelectByPath("b.md")
	if !found {
		t.Error("SelectByPath(b.md) returned false")
	}

	sel := ft.SelectedPath()
	if sel != "b.md" {
		t.Errorf("After SelectByPath, selected = %q, want b.md", sel)
	}
}

func TestFileTreeUpdate(t *testing.T) {
	paths := []string{"a.md", "b.md"}
	ft := NewFileTree(paths)

	// Select b.md
	ft.SelectByPath("b.md")

	// Update with new paths
	newPaths := []string{"a.md", "b.md", "c.md"}
	ft.Update(newPaths)

	// b.md should still be selected
	if ft.SelectedPath() != "b.md" {
		t.Errorf("After Update, selected = %q, want b.md", ft.SelectedPath())
	}

	// New file should be in the tree
	found := ft.SelectByPath("c.md")
	if !found {
		t.Error("New file c.md not found after Update")
	}
}

func TestFileTreeDirsFirst(t *testing.T) {
	paths := []string{
		"z-file.md",
		"a-folder/nested.md",
	}

	ft := NewFileTree(paths)

	// First item should be the folder (dirs first)
	node := ft.SelectedNode()
	if node == nil {
		t.Fatal("SelectedNode is nil")
	}
	if !node.IsDir {
		t.Error("First item should be directory (dirs sorted first)")
	}
}

func TestFileTreeVisibleItems(t *testing.T) {
	// Create more items than visible height
	paths := make([]string, 30)
	for i := range paths {
		paths[i] = "note" + itoa(i) + ".md"
	}

	ft := NewFileTree(paths)
	ft.SetHeight(10)

	items := ft.VisibleItems()
	if len(items) > 10 {
		t.Errorf("VisibleItems count = %d, should be <= 10", len(items))
	}

	// Move cursor down past visible area
	for i := 0; i < 15; i++ {
		ft.MoveDown()
	}

	items = ft.VisibleItems()
	if len(items) == 0 {
		t.Error("VisibleItems should not be empty after scrolling")
	}
}

func TestFileTreeRender(t *testing.T) {
	paths := []string{
		"hello.md",
		"folder/nested.md",
	}

	ft := NewFileTree(paths)
	rendered := ft.Render(40)

	if rendered == "" {
		t.Error("Render returned empty string")
	}
}
