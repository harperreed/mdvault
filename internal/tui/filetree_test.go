// ABOUTME: Tests for the file tree component covering tree building, navigation,
// ABOUTME: folder expansion/collapse, path selection, and update preservation.
package tui

import (
	"testing"
)

func TestNewFileTreeEmpty(t *testing.T) {
	ft := NewFileTree(nil)
	if ft.SelectedPath() != "" {
		t.Errorf("expected empty path for empty tree, got %q", ft.SelectedPath())
	}
}

func TestNewFileTreeBuildsFromPaths(t *testing.T) {
	paths := []string{"a.md", "b.md", "sub/c.md"}
	ft := NewFileTree(paths)

	// Should have items in the flat list
	items := ft.VisibleItems()
	if len(items) == 0 {
		t.Fatal("expected visible items, got none")
	}

	// Check that the tree has the sub directory and files
	found := make(map[string]bool)
	for _, item := range items {
		found[item.Name] = true
	}
	if !found["a.md"] {
		t.Error("expected a.md in tree")
	}
	if !found["b.md"] {
		t.Error("expected b.md in tree")
	}
	if !found["sub"] {
		t.Error("expected sub directory in tree")
	}
}

func TestFileTreeNavigation(t *testing.T) {
	paths := []string{"a.md", "b.md", "c.md"}
	ft := NewFileTree(paths)

	if ft.Cursor() != 0 {
		t.Errorf("expected cursor at 0, got %d", ft.Cursor())
	}

	ft.MoveDown()
	if ft.Cursor() != 1 {
		t.Errorf("expected cursor at 1, got %d", ft.Cursor())
	}

	ft.MoveDown()
	if ft.Cursor() != 2 {
		t.Errorf("expected cursor at 2, got %d", ft.Cursor())
	}

	// Should not go past end
	ft.MoveDown()
	if ft.Cursor() != 2 {
		t.Errorf("expected cursor to stay at 2, got %d", ft.Cursor())
	}

	ft.MoveUp()
	if ft.Cursor() != 1 {
		t.Errorf("expected cursor at 1, got %d", ft.Cursor())
	}

	// Should not go before start
	ft.MoveUp()
	ft.MoveUp()
	if ft.Cursor() != 0 {
		t.Errorf("expected cursor at 0, got %d", ft.Cursor())
	}
}

func TestFileTreeToggleDirectory(t *testing.T) {
	paths := []string{"sub/a.md", "sub/b.md", "top.md"}
	ft := NewFileTree(paths)

	// First item should be the sub directory (dirs sort first)
	node := ft.SelectedNode()
	if node == nil {
		t.Fatal("expected a selected node")
	}
	if !node.IsDir {
		t.Fatalf("expected directory, got file: %s", node.Name)
	}
	if node.Name != "sub" {
		t.Errorf("expected sub, got %s", node.Name)
	}

	itemsBefore := len(ft.VisibleItems())

	// Collapse the directory
	ft.Toggle()
	itemsAfter := len(ft.VisibleItems())
	if itemsAfter >= itemsBefore {
		t.Errorf("expected fewer items after collapse, got %d >= %d", itemsAfter, itemsBefore)
	}

	// Expand again
	ft.Toggle()
	itemsRestored := len(ft.VisibleItems())
	if itemsRestored != itemsBefore {
		t.Errorf("expected items restored after expand, got %d != %d", itemsRestored, itemsBefore)
	}
}

func TestFileTreeSelectByPath(t *testing.T) {
	paths := []string{"a.md", "b.md", "sub/c.md"}
	ft := NewFileTree(paths)

	found := ft.SelectByPath("b.md")
	if !found {
		t.Error("expected SelectByPath to find b.md")
	}
	if ft.SelectedPath() != "b.md" {
		t.Errorf("expected selected path b.md, got %q", ft.SelectedPath())
	}

	found = ft.SelectByPath("nonexistent.md")
	if found {
		t.Error("expected SelectByPath to not find nonexistent.md")
	}
}

func TestFileTreeUpdatePreservesExpansion(t *testing.T) {
	paths := []string{"sub/a.md", "sub/b.md", "top.md"}
	ft := NewFileTree(paths)

	// Collapse sub
	ft.Toggle()
	node := ft.SelectedNode()
	if node.Expanded {
		t.Error("expected sub to be collapsed")
	}

	// Update with new paths (adds a file)
	newPaths := []string{"sub/a.md", "sub/b.md", "sub/d.md", "top.md"}
	ft.Update(newPaths)

	// Sub should still be collapsed
	ft.SelectByPath("sub")
	node = ft.SelectedNode()
	if node != nil && node.Name == "sub" && node.Expanded {
		t.Error("expected sub to remain collapsed after update")
	}
}

func TestFileTreeSetHeight(t *testing.T) {
	paths := make([]string, 50)
	for i := range paths {
		paths[i] = "note" + formatCount(i) + ".md"
	}
	ft := NewFileTree(paths)

	ft.SetHeight(5)
	items := ft.VisibleItems()
	if len(items) > 5 {
		t.Errorf("expected at most 5 visible items, got %d", len(items))
	}
}

func TestFileTreeRender(t *testing.T) {
	paths := []string{"a.md", "sub/b.md"}
	ft := NewFileTree(paths)

	rendered := ft.Render(40)
	if rendered == "" {
		t.Error("expected non-empty render output")
	}
}
