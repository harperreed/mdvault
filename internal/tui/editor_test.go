// ABOUTME: Tests for the inline editor component covering open/close lifecycle,
// ABOUTME: content management, size adjustment, and view rendering.
package tui

import (
	"testing"
)

func TestEditorInitialState(t *testing.T) {
	e := NewEditor()
	if e.IsActive() {
		t.Error("expected editor to be inactive initially")
	}
	if e.FilePath() != "" {
		t.Errorf("expected empty file path initially, got %q", e.FilePath())
	}
}

func TestEditorOpenClose(t *testing.T) {
	e := NewEditor()

	e.Open("test.md", "# Hello\n\nContent here")
	if !e.IsActive() {
		t.Error("expected editor to be active after Open")
	}
	if e.FilePath() != "test.md" {
		t.Errorf("expected file path test.md, got %q", e.FilePath())
	}
	if e.Value() != "# Hello\n\nContent here" {
		t.Errorf("expected content to be set, got %q", e.Value())
	}

	e.Close()
	if e.IsActive() {
		t.Error("expected editor to be inactive after Close")
	}
}

func TestEditorSetSize(t *testing.T) {
	e := NewEditor()
	e.SetSize(100, 40)
	// Should not panic, and should update dimensions
	e.Open("test.md", "content")
	// View should render without error
	view := e.View()
	if view == "" {
		t.Error("expected non-empty view after open with set size")
	}
}

func TestEditorViewInactive(t *testing.T) {
	e := NewEditor()
	view := e.View()
	if view != "" {
		t.Errorf("expected empty view when inactive, got %q", view)
	}
}

func TestEditorViewActive(t *testing.T) {
	e := NewEditor()
	e.Open("note.md", "Some content\nWith multiple lines")

	view := e.View()
	if view == "" {
		t.Error("expected non-empty view when active")
	}
}

func TestEditorMultipleOpens(t *testing.T) {
	e := NewEditor()

	e.Open("first.md", "first content")
	if e.Value() != "first content" {
		t.Error("expected first content")
	}

	e.Open("second.md", "second content")
	if e.FilePath() != "second.md" {
		t.Errorf("expected second.md, got %q", e.FilePath())
	}
	if e.Value() != "second content" {
		t.Errorf("expected second content, got %q", e.Value())
	}
}
