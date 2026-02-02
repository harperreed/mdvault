// ABOUTME: Tests for the status bar component covering mode display, tag filter,
// ABOUTME: note count, file path, and help text rendering.
package tui

import (
	"strings"
	"testing"
)

func TestStatusBarDefaultMode(t *testing.T) {
	sb := NewStatusBar()
	sb.SetWidth(80)
	rendered := sb.Render()

	if !strings.Contains(rendered, "NORMAL") {
		t.Error("expected NORMAL mode in status bar")
	}
}

func TestStatusBarModeDisplay(t *testing.T) {
	sb := NewStatusBar()
	sb.SetWidth(80)

	tests := []struct {
		mode     Mode
		expected string
	}{
		{ModeNormal, "NORMAL"},
		{ModeEdit, "EDIT"},
		{ModeTagPicker, "TAGS"},
		{ModeCreateNote, "CREATE"},
	}

	for _, tt := range tests {
		sb.SetMode(tt.mode)
		rendered := sb.Render()
		if !strings.Contains(rendered, tt.expected) {
			t.Errorf("expected %q in status bar for mode %d, got %q", tt.expected, tt.mode, rendered)
		}
	}
}

func TestStatusBarNoteCount(t *testing.T) {
	sb := NewStatusBar()
	sb.SetWidth(120) // wide enough to fit all content on one line
	sb.SetNoteCount(42)

	rendered := sb.Render()
	if !strings.Contains(rendered, "42 notes") {
		t.Errorf("expected '42 notes' in status bar, got %q", rendered)
	}
}

func TestStatusBarTagFilter(t *testing.T) {
	sb := NewStatusBar()
	sb.SetWidth(80)
	sb.SetTagFilter("project")

	rendered := sb.Render()
	if !strings.Contains(rendered, "project") {
		t.Errorf("expected 'project' in status bar, got %q", rendered)
	}
}

func TestStatusBarFilePath(t *testing.T) {
	sb := NewStatusBar()
	sb.SetWidth(80)
	sb.SetFilePath("sub/note.md")

	rendered := sb.Render()
	if !strings.Contains(rendered, "sub/note.md") {
		t.Errorf("expected file path in status bar, got %q", rendered)
	}
}

func TestStatusBarMessage(t *testing.T) {
	sb := NewStatusBar()
	sb.SetWidth(80)
	sb.SetMessage("Saved!")

	rendered := sb.Render()
	if !strings.Contains(rendered, "Saved!") {
		t.Errorf("expected message in status bar, got %q", rendered)
	}

	sb.ClearMessage()
	rendered = sb.Render()
	if strings.Contains(rendered, "Saved!") {
		t.Error("expected message cleared from status bar")
	}
}

func TestStatusBarHelpText(t *testing.T) {
	sb := NewStatusBar()
	sb.SetWidth(120)
	sb.SetMode(ModeNormal)

	rendered := sb.Render()
	if !strings.Contains(rendered, "q:quit") {
		t.Error("expected help text with q:quit in normal mode")
	}

	sb.SetMode(ModeEdit)
	rendered = sb.Render()
	if !strings.Contains(rendered, "Ctrl+S:save") {
		t.Error("expected help text with Ctrl+S:save in edit mode")
	}
}

func TestStatusBarNarrowWidth(t *testing.T) {
	sb := NewStatusBar()
	sb.SetWidth(30) // very narrow

	// Should not panic
	rendered := sb.Render()
	if rendered == "" {
		t.Error("expected non-empty render even at narrow width")
	}
}

func TestVisibleWidth(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"hello", 5},
		{"", 0},
		{"abc", 3},
	}

	for _, tt := range tests {
		got := visibleWidth(tt.input)
		if got != tt.expected {
			t.Errorf("visibleWidth(%q) = %d, want %d", tt.input, got, tt.expected)
		}
	}
}
