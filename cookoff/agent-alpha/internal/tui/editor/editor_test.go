// ABOUTME: Tests for the inline editor TUI component.
// ABOUTME: Verifies open/close, save, cancel, and external editor integration.
package editor

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestNewEditor(t *testing.T) {
	m := New("vim")
	if m.IsActive() {
		t.Error("new editor should not be active")
	}
}

func TestOpenEditor(t *testing.T) {
	m := New("vim")
	m.Open("test.md", "# Test\n\nContent")

	if !m.IsActive() {
		t.Error("editor should be active after Open")
	}
}

func TestCloseEditor(t *testing.T) {
	m := New("vim")
	m.Open("test.md", "content")
	m.Close()

	if m.IsActive() {
		t.Error("editor should not be active after Close")
	}
}

func TestCancelEdit(t *testing.T) {
	m := New("vim")
	m.Open("test.md", "content")

	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEscape})
	if m.IsActive() {
		t.Error("editor should be inactive after Esc")
	}
	if cmd == nil {
		t.Fatal("expected CancelMsg command")
	}

	msg := cmd()
	if _, ok := msg.(CancelMsg); !ok {
		t.Errorf("expected CancelMsg, got %T", msg)
	}
}

func TestSaveEdit(t *testing.T) {
	m := New("vim")
	m.Open("test.md", "content")

	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	if m.IsActive() {
		t.Error("editor should be inactive after save")
	}
	if cmd == nil {
		t.Fatal("expected SaveMsg command")
	}

	msg := cmd()
	save, ok := msg.(SaveMsg)
	if !ok {
		t.Fatalf("expected SaveMsg, got %T", msg)
	}
	if save.Path != "test.md" {
		t.Errorf("SaveMsg.Path = %q, want %q", save.Path, "test.md")
	}
}

func TestNoUpdateWhenInactive(t *testing.T) {
	m := New("vim")
	// Not opened

	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	if cmd != nil {
		t.Error("should not produce command when inactive")
	}
}

func TestViewWhenInactive(t *testing.T) {
	m := New("vim")
	view := m.View()
	if view != "" {
		t.Errorf("inactive View = %q, want empty", view)
	}
}

func TestBuildEditorCmd(t *testing.T) {
	cmd := buildEditorCmd("nvim", "/tmp/test.md")
	if cmd.Path == "" {
		t.Error("cmd.Path should not be empty")
	}
	if len(cmd.Args) < 2 {
		t.Error("cmd.Args should have at least editor and filepath")
	}
}

func TestBuildEditorCmdDefault(t *testing.T) {
	cmd := buildEditorCmd("", "/tmp/test.md")
	if cmd.Args[0] != "vim" {
		t.Errorf("default editor = %q, want vim", cmd.Args[0])
	}
}

func TestSetSize(t *testing.T) {
	m := New("vim")
	m.SetSize(80, 24)
	if m.width != 80 || m.height != 24 {
		t.Errorf("size = %dx%d, want 80x24", m.width, m.height)
	}
}
