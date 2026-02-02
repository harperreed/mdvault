// ABOUTME: Main TUI application model that composes all sub-components and handles
// ABOUTME: key routing, focus management, and data loading in both standalone and daemon modes.
package tui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/harperreed/mdvault/internal/daemon"
	"github.com/harperreed/mdvault/internal/index"
)

// Focus represents which panel has keyboard focus.
type Focus int

const (
	FocusTree Focus = iota
	FocusViewer
	FocusBacklinks
)

// App is the top-level bubbletea model for mdvault.
type App struct {
	// Components
	fileTree  *FileTree
	viewer    *Viewer
	backlinks *BacklinksPanel
	statusBar *StatusBar
	editor    *Editor
	tagPicker *TagPicker
	nameInput textinput.Model

	// State
	focus     Focus
	mode      Mode
	tagFilter string
	workdir   string
	width     int
	height    int

	// Data source: either local index or daemon client (one is nil)
	localIndex *index.Index
	client     *daemon.Client

	// External editor command
	editorCmd string
}

// NewApp creates a new TUI application in standalone mode with a local index.
func NewApp(idx *index.Index, editorCmd string) *App {
	ni := textinput.New()
	ni.Placeholder = "filename.md"
	ni.CharLimit = 100

	return &App{
		fileTree:   NewFileTree(nil),
		viewer:     NewViewer(),
		backlinks:  NewBacklinksPanel(),
		statusBar:  NewStatusBar(),
		editor:     NewEditor(),
		tagPicker:  NewTagPicker(),
		nameInput:  ni,
		focus:      FocusTree,
		mode:       ModeNormal,
		localIndex: idx,
		workdir:    idx.Workdir(),
		editorCmd:  editorCmd,
	}
}

// NewAppWithDaemon creates a new TUI application connected to a daemon.
func NewAppWithDaemon(client *daemon.Client, workdir, editorCmd string) *App {
	ni := textinput.New()
	ni.Placeholder = "filename.md"
	ni.CharLimit = 100

	return &App{
		fileTree:  NewFileTree(nil),
		viewer:    NewViewer(),
		backlinks: NewBacklinksPanel(),
		statusBar: NewStatusBar(),
		editor:    NewEditor(),
		tagPicker: NewTagPicker(),
		nameInput: ni,
		focus:     FocusTree,
		mode:      ModeNormal,
		client:    client,
		workdir:   workdir,
		editorCmd: editorCmd,
	}
}

// Init initializes the application.
func (a *App) Init() tea.Cmd {
	return a.loadData
}

// Update handles incoming messages and key events.
func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		a.updateLayout()
		return a, nil

	case dataLoadedMsg:
		a.applyData(msg)
		return a, nil

	case noteLoadedMsg:
		a.viewer.SetContent(msg.path, msg.title, msg.content)
		a.backlinks.SetBacklinks(msg.backlinks)
		a.statusBar.SetFilePath(msg.path)
		return a, nil

	case noteSavedMsg:
		if msg.Err != nil {
			a.statusBar.SetMessage(fmt.Sprintf("Save failed: %v", msg.Err))
			return a, nil
		}
		a.statusBar.SetMessage("Saved!")
		return a, a.loadData

	case noteCreatedMsg:
		if msg.Err != nil {
			a.statusBar.SetMessage(fmt.Sprintf("Create failed: %v", msg.Err))
			return a, nil
		}
		a.statusBar.SetMessage("Created: " + msg.path)
		return a, a.loadData

	case editorFinishedMsg:
		return a, a.loadData

	case tea.KeyMsg:
		return a.handleKey(msg)
	}

	// Pass through to active sub-component
	if a.mode == ModeEdit {
		cmd := a.editor.Update(msg)
		return a, cmd
	}

	return a, nil
}

// View renders the entire TUI.
func (a *App) View() string {
	if a.width == 0 {
		return "Loading..."
	}

	// Tag picker overlay takes priority
	if a.tagPicker.IsActive() {
		overlay := a.tagPicker.Render(a.width, a.height-2)
		status := a.statusBar.Render()
		return overlay + "\n" + status
	}

	// Editor overlay takes priority
	if a.editor.IsActive() {
		editorView := a.editor.View()
		status := a.statusBar.Render()
		return editorView + "\n" + status
	}

	// Create note input overlay
	if a.mode == ModeCreateNote {
		content := titleStyle.Render("  Create New Note") + "\n" +
			mutedStyle.Render("  \u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500") + "\n" +
			"  " + a.nameInput.View()
		boxWidth := a.width / 3
		if boxWidth < 30 {
			boxWidth = 30
		}
		overlay := activePanelStyle.Width(boxWidth).Render(content)
		status := a.statusBar.Render()
		return overlay + "\n" + status
	}

	// Normal layout: tree | viewer + backlinks
	treeWidth := a.width / 4
	if treeWidth < 20 {
		treeWidth = 20
	}
	contentWidth := a.width - treeWidth - 3 // border + padding

	contentHeight := a.height - 3 // status bar

	// File tree panel
	treeStyle := panelStyle
	if a.focus == FocusTree {
		treeStyle = activePanelStyle
	}
	treeContent := a.fileTree.Render(treeWidth - 4)
	treePanel := treeStyle.Width(treeWidth).Height(contentHeight).Render(treeContent)

	// Right side: viewer + backlinks
	backlinkHeight := 6
	viewerHeight := contentHeight - backlinkHeight - 2

	viewerStyle := panelStyle
	if a.focus == FocusViewer {
		viewerStyle = activePanelStyle
	}
	a.viewer.SetSize(contentWidth-4, viewerHeight)
	viewerContent := a.viewer.Render()
	viewerPanel := viewerStyle.Width(contentWidth).Height(viewerHeight).Render(viewerContent)

	backlinkPanelStyle := panelStyle
	if a.focus == FocusBacklinks {
		backlinkPanelStyle = activePanelStyle
	}
	a.backlinks.SetSize(contentWidth-4, backlinkHeight)
	backlinkContent := a.backlinks.Render()
	backlinkPanel := backlinkPanelStyle.Width(contentWidth).Height(backlinkHeight).Render(backlinkContent)

	rightPanel := lipgloss.JoinVertical(lipgloss.Left, viewerPanel, backlinkPanel)
	mainView := lipgloss.JoinHorizontal(lipgloss.Top, treePanel, rightPanel)

	// Status bar
	a.statusBar.SetWidth(a.width)
	status := a.statusBar.Render()

	return mainView + "\n" + status
}

func (a *App) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	// Global quit
	if key == "ctrl+c" {
		return a, tea.Quit
	}

	// Mode-specific handling
	switch a.mode {
	case ModeEdit:
		return a.handleEditKey(msg)
	case ModeTagPicker:
		return a.handleTagPickerKey(msg)
	case ModeCreateNote:
		return a.handleCreateNoteKey(msg)
	}

	// Normal mode key handling
	switch key {
	case "q":
		return a, tea.Quit
	case "tab":
		a.cycleFocus()
		return a, nil
	case "shift+tab":
		a.cycleFocusBack()
		return a, nil
	case "j", "down":
		return a.handleNavDown()
	case "k", "up":
		return a.handleNavUp()
	case "enter", "l", "right":
		return a.handleSelect()
	case "h", "left":
		if a.focus == FocusTree {
			node := a.fileTree.SelectedNode()
			if node != nil && node.IsDir && node.Expanded {
				a.fileTree.Toggle()
			}
		}
		return a, nil
	case "e":
		return a.startEdit()
	case "E":
		return a.openExternalEditor()
	case "t":
		return a.showTagPicker()
	case "n":
		return a.startCreateNote()
	case "pgdown", "ctrl+d":
		if a.focus == FocusViewer {
			a.viewer.PageDown()
		}
		return a, nil
	case "pgup", "ctrl+u":
		if a.focus == FocusViewer {
			a.viewer.PageUp()
		}
		return a, nil
	case "g":
		if a.focus == FocusViewer {
			a.viewer.ScrollToTop()
		}
		return a, nil
	}

	return a, nil
}

func (a *App) handleEditKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	switch key {
	case "esc":
		a.editor.Close()
		a.mode = ModeNormal
		a.statusBar.SetMode(ModeNormal)
		return a, nil
	case "ctrl+s":
		content := a.editor.Value()
		path := a.editor.FilePath()
		a.editor.Close()
		a.mode = ModeNormal
		a.statusBar.SetMode(ModeNormal)
		return a, a.saveNote(path, content)
	}

	cmd := a.editor.Update(msg)
	return a, cmd
}

func (a *App) handleTagPickerKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	switch key {
	case "esc":
		a.tagPicker.Hide()
		a.mode = ModeNormal
		a.statusBar.SetMode(ModeNormal)
		return a, nil
	case "j", "down":
		a.tagPicker.MoveDown()
		return a, nil
	case "k", "up":
		a.tagPicker.MoveUp()
		return a, nil
	case "enter":
		tag := a.tagPicker.Select()
		a.tagFilter = tag
		a.tagPicker.Hide()
		a.mode = ModeNormal
		a.statusBar.SetMode(ModeNormal)
		a.statusBar.SetTagFilter(tag)
		return a, a.loadData
	}

	return a, nil
}

func (a *App) handleCreateNoteKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	switch key {
	case "esc":
		a.mode = ModeNormal
		a.statusBar.SetMode(ModeNormal)
		a.nameInput.Blur()
		return a, nil
	case "enter":
		name := a.nameInput.Value()
		if name == "" {
			return a, nil
		}
		if !strings.HasSuffix(name, ".md") {
			name += ".md"
		}
		a.mode = ModeNormal
		a.statusBar.SetMode(ModeNormal)
		a.nameInput.Blur()
		a.nameInput.SetValue("")
		return a, a.createNote(name)
	}

	var cmd tea.Cmd
	a.nameInput, cmd = a.nameInput.Update(msg)
	return a, cmd
}

func (a *App) handleNavDown() (tea.Model, tea.Cmd) {
	switch a.focus {
	case FocusTree:
		a.fileTree.MoveDown()
	case FocusViewer:
		a.viewer.ScrollDown()
	case FocusBacklinks:
		a.backlinks.MoveDown()
	}
	return a, nil
}

func (a *App) handleNavUp() (tea.Model, tea.Cmd) {
	switch a.focus {
	case FocusTree:
		a.fileTree.MoveUp()
	case FocusViewer:
		a.viewer.ScrollUp()
	case FocusBacklinks:
		a.backlinks.MoveUp()
	}
	return a, nil
}

func (a *App) handleSelect() (tea.Model, tea.Cmd) {
	switch a.focus {
	case FocusTree:
		node := a.fileTree.SelectedNode()
		if node == nil {
			return a, nil
		}
		if node.IsDir {
			a.fileTree.Toggle()
			return a, nil
		}
		return a, a.loadNote(node.RelPath)
	case FocusBacklinks:
		path := a.backlinks.SelectedPath()
		if path != "" {
			a.fileTree.SelectByPath(path)
			a.focus = FocusTree
			return a, a.loadNote(path)
		}
	}
	return a, nil
}

func (a *App) cycleFocus() {
	switch a.focus {
	case FocusTree:
		a.focus = FocusViewer
	case FocusViewer:
		a.focus = FocusBacklinks
	case FocusBacklinks:
		a.focus = FocusTree
	}
}

func (a *App) cycleFocusBack() {
	switch a.focus {
	case FocusTree:
		a.focus = FocusBacklinks
	case FocusViewer:
		a.focus = FocusTree
	case FocusBacklinks:
		a.focus = FocusViewer
	}
}

func (a *App) startEdit() (tea.Model, tea.Cmd) {
	if a.viewer.Content() == "" {
		return a, nil
	}
	a.mode = ModeEdit
	a.statusBar.SetMode(ModeEdit)
	a.editor.SetSize(a.width-4, a.height-4)
	a.editor.Open(a.viewer.Path(), a.viewer.Content())
	return a, nil
}

func (a *App) openExternalEditor() (tea.Model, tea.Cmd) {
	path := a.viewer.Path()
	if path == "" {
		return a, nil
	}

	absPath := filepath.Join(a.workdir, path)
	cmd := exec.Command(a.editorCmd, absPath)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return a, tea.ExecProcess(cmd, func(err error) tea.Msg {
		return editorFinishedMsg{err: err}
	})
}

func (a *App) showTagPicker() (tea.Model, tea.Cmd) {
	tags := a.getAllTags()
	a.tagPicker.SetTags(tags)
	a.tagPicker.Show()
	a.mode = ModeTagPicker
	a.statusBar.SetMode(ModeTagPicker)
	return a, nil
}

func (a *App) startCreateNote() (tea.Model, tea.Cmd) {
	a.mode = ModeCreateNote
	a.statusBar.SetMode(ModeCreateNote)
	a.nameInput.Focus()
	return a, textinput.Blink
}

func (a *App) updateLayout() {
	treeHeight := a.height - 3
	if treeHeight < 5 {
		treeHeight = 5
	}
	a.fileTree.SetHeight(treeHeight)
	a.tagPicker.SetHeight(a.height - 4)
}

// Data loading functions that work in both standalone and daemon mode.

type dataLoadedMsg struct {
	paths     []string
	tags      []string
	noteCount int
}

type noteLoadedMsg struct {
	path      string
	title     string
	content   string
	backlinks []string
}

type noteSavedMsg struct{ Err error }
type noteCreatedMsg struct {
	path string
	Err  error
}
type editorFinishedMsg struct{ err error }

func (a *App) loadData() tea.Msg {
	var paths []string
	var tags []string

	if a.client != nil {
		// Daemon mode
		notes, err := a.client.ListNotes()
		if err != nil {
			return dataLoadedMsg{}
		}
		for _, n := range notes {
			if a.tagFilter != "" {
				hasTag := false
				for _, t := range n.Tags {
					if t == a.tagFilter {
						hasTag = true
						break
					}
				}
				if !hasTag {
					continue
				}
			}
			paths = append(paths, n.Path)
		}
		remoteTags, err := a.client.GetTags()
		if err == nil {
			tags = remoteTags
		}
	} else if a.localIndex != nil {
		// Standalone mode
		if a.tagFilter != "" {
			paths = a.localIndex.PathsWithTag(a.tagFilter)
		} else {
			paths = a.localIndex.AllPaths()
		}
		tags = a.localIndex.AllTags()
	}

	return dataLoadedMsg{
		paths:     paths,
		tags:      tags,
		noteCount: len(paths),
	}
}

func (a *App) applyData(msg dataLoadedMsg) {
	a.fileTree.Update(msg.paths)
	a.statusBar.SetNoteCount(msg.noteCount)
}

func (a *App) loadNote(relPath string) tea.Cmd {
	return func() tea.Msg {
		var title, content string
		var backlinks []string

		if a.client != nil {
			note, err := a.client.GetNote(relPath)
			if err != nil {
				return noteLoadedMsg{path: relPath, title: relPath}
			}
			title = note.Title
			content = note.Content
			bl, err := a.client.GetBacklinks(relPath)
			if err == nil {
				backlinks = bl
			}
		} else if a.localIndex != nil {
			note, ok := a.localIndex.Get(relPath)
			if !ok {
				return noteLoadedMsg{path: relPath, title: relPath}
			}
			title = note.Title
			content = note.Content
			backlinks = a.localIndex.BacklinksFor(relPath)
		}

		return noteLoadedMsg{
			path:      relPath,
			title:     title,
			content:   content,
			backlinks: backlinks,
		}
	}
}

func (a *App) saveNote(relPath, content string) tea.Cmd {
	return func() tea.Msg {
		if a.client != nil {
			if err := a.client.SaveNote(relPath, content); err != nil {
				return noteSavedMsg{Err: err}
			}
		} else if a.localIndex != nil {
			absPath := filepath.Join(a.workdir, relPath)
			if err := os.WriteFile(absPath, []byte(content), 0644); err != nil {
				return noteSavedMsg{Err: err}
			}
			// Re-index the file
			if err := a.localIndex.UpdateFile(relPath); err != nil {
				return noteSavedMsg{Err: err}
			}
		}
		return noteSavedMsg{}
	}
}

func (a *App) createNote(name string) tea.Cmd {
	return func() tea.Msg {
		if a.client != nil {
			if err := a.client.CreateNote(name); err != nil {
				return noteCreatedMsg{path: name, Err: err}
			}
		} else if a.localIndex != nil {
			absPath := filepath.Join(a.workdir, name)
			dir := filepath.Dir(absPath)
			if err := os.MkdirAll(dir, 0755); err != nil {
				return noteCreatedMsg{path: name, Err: err}
			}
			title := strings.TrimSuffix(filepath.Base(name), ".md")
			content := fmt.Sprintf("# %s\n\n", title)
			if err := os.WriteFile(absPath, []byte(content), 0644); err != nil {
				return noteCreatedMsg{path: name, Err: err}
			}
			if err := a.localIndex.UpdateFile(name); err != nil {
				return noteCreatedMsg{path: name, Err: err}
			}
		}
		return noteCreatedMsg{path: name}
	}
}

func (a *App) getAllTags() []string {
	if a.client != nil {
		tags, err := a.client.GetTags()
		if err != nil {
			return nil
		}
		return tags
	}
	if a.localIndex != nil {
		return a.localIndex.AllTags()
	}
	return nil
}
