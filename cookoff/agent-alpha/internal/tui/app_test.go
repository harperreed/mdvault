// ABOUTME: Tests for the root TUI application model.
// ABOUTME: Verifies focus cycling, component composition, and message routing.
package tui

import (
	"testing"
)

func TestCycleFocus(t *testing.T) {
	m := Model{focus: FocusTree}

	m.cycleFocus()
	if m.focus != FocusViewer {
		t.Errorf("after tree, focus = %d, want FocusViewer", m.focus)
	}

	m.cycleFocus()
	if m.focus != FocusBacklinks {
		t.Errorf("from viewer, focus = %d, want FocusBacklinks", m.focus)
	}

	m.cycleFocus()
	if m.focus != FocusTree {
		t.Errorf("from backlinks, focus = %d, want FocusTree", m.focus)
	}
}

func TestFocusFromBacklinks(t *testing.T) {
	m := Model{focus: FocusBacklinks}
	m.cycleFocus()
	if m.focus != FocusTree {
		t.Errorf("from backlinks, focus = %d, want FocusTree", m.focus)
	}
}

func TestNewModel(t *testing.T) {
	m := NewModel(nil, "/tmp/notes", "vim")
	if m.focus != FocusTree {
		t.Errorf("initial focus = %d, want FocusTree", m.focus)
	}
	if m.workdir != "/tmp/notes" {
		t.Errorf("workdir = %q, want %q", m.workdir, "/tmp/notes")
	}
	if m.editorCmd != "vim" {
		t.Errorf("editorCmd = %q, want %q", m.editorCmd, "vim")
	}
}

func TestRenderStatusEditor(t *testing.T) {
	m := Model{
		focus: FocusEditor,
		width: 80,
	}
	status := m.renderStatus()
	if status == "" {
		t.Error("editor status should not be empty")
	}
}

func TestRenderStatusNewNote(t *testing.T) {
	m := Model{
		focus:        FocusNewNote,
		newNoteInput: "test",
		width:        80,
	}
	status := m.renderStatus()
	if status == "" {
		t.Error("new note status should not be empty")
	}
}

func TestRenderStatusTagPicker(t *testing.T) {
	m := Model{
		focus: FocusTagPicker,
		tags:  []string{"go", "test"},
		width: 80,
	}
	status := m.renderStatus()
	if status == "" {
		t.Error("tag picker status should not be empty")
	}
}
