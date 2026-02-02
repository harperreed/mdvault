// ABOUTME: Tests for the main TUI application model covering initialization,
// ABOUTME: data loading, key handling, focus cycling, and mode transitions.
package tui

import (
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/harperreed/mdvault/internal/index"
)

func setupTestApp(t *testing.T) (*App, string) {
	t.Helper()

	dir := t.TempDir()

	// Create some test notes
	writeTestFile(t, dir, "hello.md", "# Hello\n\nWorld #greeting\n")
	writeTestFile(t, dir, "links.md", "# Links\n\nSee [[hello]] for info\n")
	writeTestFile(t, dir, "sub/nested.md", "# Nested\n\n#project\n")

	idx := index.New(dir)
	if err := idx.ScanWorkdir(); err != nil {
		t.Fatalf("scan workdir: %v", err)
	}

	app := NewApp(idx, "vim")
	return app, dir
}

func writeTestFile(t *testing.T, dir, relPath, content string) {
	t.Helper()
	absPath := filepath.Join(dir, relPath)
	if err := os.MkdirAll(filepath.Dir(absPath), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(absPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestAppInit(t *testing.T) {
	app, _ := setupTestApp(t)

	cmd := app.Init()
	if cmd == nil {
		t.Fatal("expected Init to return a command")
	}

	// Execute the command to get the loaded data
	msg := cmd()
	dataMsg, ok := msg.(dataLoadedMsg)
	if !ok {
		t.Fatalf("expected dataLoadedMsg, got %T", msg)
	}

	if dataMsg.noteCount != 3 {
		t.Errorf("expected 3 notes, got %d", dataMsg.noteCount)
	}
}

func TestAppWindowSize(t *testing.T) {
	app, _ := setupTestApp(t)

	model, _ := app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	updatedApp := model.(*App)
	if updatedApp.width != 120 {
		t.Errorf("expected width 120, got %d", updatedApp.width)
	}
	if updatedApp.height != 40 {
		t.Errorf("expected height 40, got %d", updatedApp.height)
	}
}

func TestAppDataLoaded(t *testing.T) {
	app, _ := setupTestApp(t)
	app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})

	model, _ := app.Update(dataLoadedMsg{
		paths:     []string{"hello.md", "links.md", "sub/nested.md"},
		noteCount: 3,
	})
	updatedApp := model.(*App)
	_ = updatedApp // should apply without error
}

func TestAppFocusCycle(t *testing.T) {
	app, _ := setupTestApp(t)
	app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})

	if app.focus != FocusTree {
		t.Error("expected initial focus on tree")
	}

	// Tab should cycle focus
	model, _ := app.Update(tea.KeyMsg{Type: tea.KeyTab})
	updatedApp := model.(*App)
	if updatedApp.focus != FocusViewer {
		t.Errorf("expected focus on viewer after tab, got %d", updatedApp.focus)
	}

	model, _ = updatedApp.Update(tea.KeyMsg{Type: tea.KeyTab})
	updatedApp = model.(*App)
	if updatedApp.focus != FocusBacklinks {
		t.Errorf("expected focus on backlinks after second tab, got %d", updatedApp.focus)
	}

	model, _ = updatedApp.Update(tea.KeyMsg{Type: tea.KeyTab})
	updatedApp = model.(*App)
	if updatedApp.focus != FocusTree {
		t.Errorf("expected focus back on tree after third tab, got %d", updatedApp.focus)
	}
}

func TestAppFocusCycleBack(t *testing.T) {
	app, _ := setupTestApp(t)
	app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})

	// Shift+Tab should cycle focus backward
	model, _ := app.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	updatedApp := model.(*App)
	if updatedApp.focus != FocusBacklinks {
		t.Errorf("expected focus on backlinks after shift+tab, got %d", updatedApp.focus)
	}
}

func TestAppQuit(t *testing.T) {
	app, _ := setupTestApp(t)
	app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})

	_, cmd := app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if cmd == nil {
		t.Error("expected quit command")
	}
}

func TestAppCtrlCQuit(t *testing.T) {
	app, _ := setupTestApp(t)
	app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})

	_, cmd := app.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Error("expected quit command from ctrl+c")
	}
}

func TestAppShowTagPicker(t *testing.T) {
	app, _ := setupTestApp(t)
	app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})

	model, _ := app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'t'}})
	updatedApp := model.(*App)
	if updatedApp.mode != ModeTagPicker {
		t.Errorf("expected tag picker mode, got %d", updatedApp.mode)
	}
	if !updatedApp.tagPicker.IsActive() {
		t.Error("expected tag picker to be active")
	}
}

func TestAppTagPickerEscape(t *testing.T) {
	app, _ := setupTestApp(t)
	app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})

	// Open tag picker
	app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'t'}})

	// Escape should close it
	model, _ := app.Update(tea.KeyMsg{Type: tea.KeyEscape})
	updatedApp := model.(*App)
	if updatedApp.mode != ModeNormal {
		t.Errorf("expected normal mode after escape, got %d", updatedApp.mode)
	}
	if updatedApp.tagPicker.IsActive() {
		t.Error("expected tag picker to be inactive after escape")
	}
}

func TestAppCreateNoteMode(t *testing.T) {
	app, _ := setupTestApp(t)
	app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})

	model, _ := app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	updatedApp := model.(*App)
	if updatedApp.mode != ModeCreateNote {
		t.Errorf("expected create note mode, got %d", updatedApp.mode)
	}
}

func TestAppCreateNoteEscape(t *testing.T) {
	app, _ := setupTestApp(t)
	app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})

	// Enter create mode
	app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})

	// Escape
	model, _ := app.Update(tea.KeyMsg{Type: tea.KeyEscape})
	updatedApp := model.(*App)
	if updatedApp.mode != ModeNormal {
		t.Errorf("expected normal mode after escape, got %d", updatedApp.mode)
	}
}

func TestAppViewEmpty(t *testing.T) {
	app, _ := setupTestApp(t)

	// Before window size is set
	view := app.View()
	if view != "Loading..." {
		t.Errorf("expected 'Loading...' before window size, got %q", view)
	}
}

func TestAppViewNormal(t *testing.T) {
	app, _ := setupTestApp(t)
	app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})

	// Apply some data
	app.Update(dataLoadedMsg{
		paths:     []string{"hello.md", "links.md"},
		noteCount: 2,
	})

	view := app.View()
	if view == "" {
		t.Error("expected non-empty view in normal mode")
	}
}

func TestAppNavigation(t *testing.T) {
	app, _ := setupTestApp(t)
	app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	app.Update(dataLoadedMsg{
		paths:     []string{"a.md", "b.md", "c.md"},
		noteCount: 3,
	})

	// j should move down in tree
	app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	if app.fileTree.Cursor() != 1 {
		t.Errorf("expected cursor at 1 after j, got %d", app.fileTree.Cursor())
	}

	// k should move up in tree
	app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
	if app.fileTree.Cursor() != 0 {
		t.Errorf("expected cursor at 0 after k, got %d", app.fileTree.Cursor())
	}
}

func TestAppEditModeRequiresContent(t *testing.T) {
	app, _ := setupTestApp(t)
	app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})

	// Try to enter edit mode without content loaded
	model, _ := app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'e'}})
	updatedApp := model.(*App)
	if updatedApp.mode != ModeNormal {
		t.Error("expected to stay in normal mode when no content is loaded")
	}
}

func TestAppLoadNote(t *testing.T) {
	app, _ := setupTestApp(t)
	app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})

	cmd := app.loadNote("hello.md")
	if cmd == nil {
		t.Fatal("expected loadNote to return a command")
	}

	msg := cmd()
	noteMsg, ok := msg.(noteLoadedMsg)
	if !ok {
		t.Fatalf("expected noteLoadedMsg, got %T", msg)
	}

	if noteMsg.path != "hello.md" {
		t.Errorf("expected path hello.md, got %q", noteMsg.path)
	}
	if noteMsg.title != "Hello" {
		t.Errorf("expected title Hello, got %q", noteMsg.title)
	}
	if noteMsg.content == "" {
		t.Error("expected non-empty content")
	}
}

func TestAppNoteLoadedUpdatesViewer(t *testing.T) {
	app, _ := setupTestApp(t)
	app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})

	app.Update(noteLoadedMsg{
		path:      "test.md",
		title:     "Test Title",
		content:   "Hello content",
		backlinks: []string{"other.md"},
	})

	if app.viewer.Path() != "test.md" {
		t.Errorf("expected viewer path test.md, got %q", app.viewer.Path())
	}
	if app.viewer.Title() != "Test Title" {
		t.Errorf("expected viewer title Test Title, got %q", app.viewer.Title())
	}
	if app.backlinks.Count() != 1 {
		t.Errorf("expected 1 backlink, got %d", app.backlinks.Count())
	}
}

func TestAppSaveNote(t *testing.T) {
	app, dir := setupTestApp(t)
	app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})

	cmd := app.saveNote("hello.md", "# Hello\n\nUpdated content\n")
	msg := cmd()
	if _, ok := msg.(noteSavedMsg); !ok {
		t.Fatalf("expected noteSavedMsg, got %T", msg)
	}

	// Verify file was written
	content, err := os.ReadFile(filepath.Join(dir, "hello.md"))
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	if string(content) != "# Hello\n\nUpdated content\n" {
		t.Errorf("unexpected file content: %q", string(content))
	}
}

func TestAppCreateNote(t *testing.T) {
	app, dir := setupTestApp(t)
	app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})

	cmd := app.createNote("new-note.md")
	msg := cmd()
	created, ok := msg.(noteCreatedMsg)
	if !ok {
		t.Fatalf("expected noteCreatedMsg, got %T", msg)
	}
	if created.path != "new-note.md" {
		t.Errorf("expected path new-note.md, got %q", created.path)
	}

	// Verify file was created
	content, err := os.ReadFile(filepath.Join(dir, "new-note.md"))
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	if string(content) != "# new-note\n\n" {
		t.Errorf("unexpected file content: %q", string(content))
	}
}

func TestAppTagFilter(t *testing.T) {
	app, _ := setupTestApp(t)
	app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})

	// Set a tag filter and load data
	app.tagFilter = "greeting"
	cmd := app.Init()
	msg := cmd()
	dataMsg := msg.(dataLoadedMsg)

	// Should only get notes with the greeting tag
	if dataMsg.noteCount != 1 {
		t.Errorf("expected 1 note with greeting tag, got %d", dataMsg.noteCount)
	}
}
