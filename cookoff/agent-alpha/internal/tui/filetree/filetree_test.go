// ABOUTME: Tests for the file tree TUI component.
// ABOUTME: Verifies navigation, expand/collapse, and selection behavior.
package filetree

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/harper/mdfriend/internal/domain"
)

func makeTestTree() *domain.FileNode {
	return &domain.FileNode{
		Name:  "notes",
		Path:  "",
		IsDir: true,
		Children: []*domain.FileNode{
			{
				Name:  "folder",
				Path:  "folder",
				IsDir: true,
				Children: []*domain.FileNode{
					{Name: "a.md", Path: "folder/a.md", IsDir: false},
					{Name: "b.md", Path: "folder/b.md", IsDir: false},
				},
			},
			{Name: "root.md", Path: "root.md", IsDir: false},
		},
	}
}

func TestNewFileTree(t *testing.T) {
	m := New()
	if m.cursor != 0 {
		t.Errorf("initial cursor = %d, want 0", m.cursor)
	}
}

func TestSetTree(t *testing.T) {
	m := New()
	tree := makeTestTree()
	m.SetTree(tree)

	// Root children: folder/ and root.md = 2 items
	if len(m.items) != 2 {
		t.Errorf("items = %d, want 2 (folder collapsed)", len(m.items))
	}
}

func TestNavigateDown(t *testing.T) {
	m := New()
	m.SetTree(makeTestTree())

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	if m.cursor != 1 {
		t.Errorf("cursor after j = %d, want 1", m.cursor)
	}
}

func TestNavigateUp(t *testing.T) {
	m := New()
	m.SetTree(makeTestTree())

	// Move down then up
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("k")})
	if m.cursor != 0 {
		t.Errorf("cursor after k = %d, want 0", m.cursor)
	}
}

func TestExpandDirectory(t *testing.T) {
	m := New()
	m.SetTree(makeTestTree())

	// Cursor on folder/, press enter to expand
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	// Should now show: folder/, a.md, b.md, root.md = 4 items
	if len(m.items) != 4 {
		t.Errorf("items after expand = %d, want 4", len(m.items))
	}
}

func TestCollapseDirectory(t *testing.T) {
	m := New()
	tree := makeTestTree()
	tree.Children[0].Expanded = true
	m.SetTree(tree)

	// folder/ is expanded, press enter to collapse
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if len(m.items) != 2 {
		t.Errorf("items after collapse = %d, want 2", len(m.items))
	}
}

func TestSelectFile(t *testing.T) {
	m := New()
	m.SetTree(makeTestTree())

	// Move to root.md (index 1)
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})

	// Press enter on file
	var cmd tea.Cmd
	m, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})

	if cmd == nil {
		t.Fatal("expected command after selecting file")
	}

	msg := cmd()
	sel, ok := msg.(SelectedMsg)
	if !ok {
		t.Fatalf("expected SelectedMsg, got %T", msg)
	}
	if sel.Path != "root.md" {
		t.Errorf("SelectedMsg.Path = %q, want %q", sel.Path, "root.md")
	}
}

func TestCursorBounds(t *testing.T) {
	m := New()
	m.SetTree(makeTestTree())

	// Try to go above 0
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("k")})
	if m.cursor != 0 {
		t.Errorf("cursor shouldn't go below 0, got %d", m.cursor)
	}

	// Go to end and try to go past
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	if m.cursor != 1 { // Only 2 items
		t.Errorf("cursor at end = %d, want 1", m.cursor)
	}
}

func TestSelectedPath(t *testing.T) {
	m := New()
	m.SetTree(makeTestTree())

	path := m.SelectedPath()
	if path != "folder" {
		t.Errorf("SelectedPath = %q, want %q", path, "folder")
	}
}

func TestView(t *testing.T) {
	m := New()
	m.SetTree(makeTestTree())
	m.SetSize(40, 10)

	view := m.View()
	if view == "" {
		t.Error("View should not be empty")
	}
}

func TestEmptyTree(t *testing.T) {
	m := New()
	view := m.View()
	if view != "  (empty)" {
		t.Errorf("empty View = %q, want %q", view, "  (empty)")
	}
}
