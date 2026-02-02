// ABOUTME: Tests for the backlinks panel TUI component.
// ABOUTME: Verifies list display, navigation, and selection behavior.
package backlinks

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestNewBacklinks(t *testing.T) {
	m := New()
	if m.focused {
		t.Error("new backlinks should not be focused")
	}
}

func TestSetLinks(t *testing.T) {
	m := New()
	m.SetLinks([]string{"a.md", "b.md"})

	view := m.View()
	if !strings.Contains(view, "a.md") {
		t.Error("view should contain a.md")
	}
	if !strings.Contains(view, "b.md") {
		t.Error("view should contain b.md")
	}
}

func TestEmptyLinks(t *testing.T) {
	m := New()
	m.SetLinks(nil)

	view := m.View()
	if !strings.Contains(view, "(none)") {
		t.Errorf("empty view = %q, should contain '(none)'", view)
	}
}

func TestNavigateBacklinks(t *testing.T) {
	m := New()
	m.SetLinks([]string{"a.md", "b.md", "c.md"})
	m.SetFocused(true)

	// Navigate down
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	if m.cursor != 1 {
		t.Errorf("cursor after j = %d, want 1", m.cursor)
	}

	// Navigate up
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("k")})
	if m.cursor != 0 {
		t.Errorf("cursor after k = %d, want 0", m.cursor)
	}
}

func TestSelectBacklink(t *testing.T) {
	m := New()
	m.SetLinks([]string{"target.md"})
	m.SetFocused(true)

	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("expected command on enter")
	}

	msg := cmd()
	follow, ok := msg.(FollowMsg)
	if !ok {
		t.Fatalf("expected FollowMsg, got %T", msg)
	}
	if follow.Path != "target.md" {
		t.Errorf("FollowMsg.Path = %q, want %q", follow.Path, "target.md")
	}
}

func TestNoUpdateWhenUnfocused(t *testing.T) {
	m := New()
	m.SetLinks([]string{"a.md"})
	// Not focused

	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil {
		t.Error("should not produce command when unfocused")
	}
}

func TestCursorBounds(t *testing.T) {
	m := New()
	m.SetLinks([]string{"a.md", "b.md"})
	m.SetFocused(true)

	// Try to go below 0
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("k")})
	if m.cursor != 0 {
		t.Errorf("cursor below 0: %d", m.cursor)
	}

	// Go to end
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	if m.cursor != 1 {
		t.Errorf("cursor past end: %d, want 1", m.cursor)
	}
}
