// ABOUTME: Tests for the backlinks panel component covering display, navigation,
// ABOUTME: and selection of backlink entries.
package tui

import (
	"strings"
	"testing"
)

func TestBacklinksPanelEmpty(t *testing.T) {
	bp := NewBacklinksPanel()
	rendered := bp.Render()
	if !strings.Contains(rendered, "No backlinks") {
		t.Error("expected 'No backlinks' message for empty panel")
	}
}

func TestBacklinksPanelSetBacklinks(t *testing.T) {
	bp := NewBacklinksPanel()
	bp.SetBacklinks([]string{"a.md", "b.md", "c.md"})

	if bp.Count() != 3 {
		t.Errorf("expected count 3, got %d", bp.Count())
	}

	rendered := bp.Render()
	if !strings.Contains(rendered, "a.md") {
		t.Error("expected a.md in rendered output")
	}
	if !strings.Contains(rendered, "(3)") {
		t.Error("expected count (3) in header")
	}
}

func TestBacklinksPanelNavigation(t *testing.T) {
	bp := NewBacklinksPanel()
	bp.SetBacklinks([]string{"a.md", "b.md", "c.md"})

	if bp.SelectedPath() != "a.md" {
		t.Errorf("expected initial selection a.md, got %q", bp.SelectedPath())
	}

	bp.MoveDown()
	if bp.SelectedPath() != "b.md" {
		t.Errorf("expected b.md after move down, got %q", bp.SelectedPath())
	}

	bp.MoveDown()
	if bp.SelectedPath() != "c.md" {
		t.Errorf("expected c.md after second move down, got %q", bp.SelectedPath())
	}

	// Should not go past end
	bp.MoveDown()
	if bp.SelectedPath() != "c.md" {
		t.Errorf("expected cursor to stay at c.md, got %q", bp.SelectedPath())
	}

	bp.MoveUp()
	if bp.SelectedPath() != "b.md" {
		t.Errorf("expected b.md after move up, got %q", bp.SelectedPath())
	}

	// Should not go before start
	bp.MoveUp()
	bp.MoveUp()
	if bp.SelectedPath() != "a.md" {
		t.Errorf("expected a.md after multiple up, got %q", bp.SelectedPath())
	}
}

func TestBacklinksPanelSetSize(t *testing.T) {
	bp := NewBacklinksPanel()
	bp.SetSize(50, 10)

	bp.SetBacklinks([]string{"a.md", "b.md"})
	rendered := bp.Render()
	if rendered == "" {
		t.Error("expected non-empty render after SetSize")
	}
}

func TestBacklinksPanelSelectedPathEmpty(t *testing.T) {
	bp := NewBacklinksPanel()
	if bp.SelectedPath() != "" {
		t.Errorf("expected empty selected path for empty panel, got %q", bp.SelectedPath())
	}
}

func TestBacklinksPanelReset(t *testing.T) {
	bp := NewBacklinksPanel()
	bp.SetBacklinks([]string{"a.md", "b.md", "c.md"})
	bp.MoveDown()
	bp.MoveDown()

	// Setting new backlinks should reset cursor
	bp.SetBacklinks([]string{"x.md", "y.md"})
	if bp.SelectedPath() != "x.md" {
		t.Errorf("expected cursor reset to x.md, got %q", bp.SelectedPath())
	}
}
