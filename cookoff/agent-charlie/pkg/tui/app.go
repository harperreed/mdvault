// ABOUTME: Main TUI application model using bubbletea, wiring together the file tree,
// ABOUTME: content viewer, backlinks panel, editor, tag picker, and status bar components.
package tui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/harper/mdfriend/pkg/index"
)

// FocusPanel tracks which panel has keyboard focus.
type FocusPanel int

const (
	FocusTree FocusPanel = iota
	FocusViewer
	FocusBacklinks
)

// FileChangedMsg is sent when the watcher detects a file change.
type FileChangedMsg struct {
	RelPath string
}

// App is the main bubbletea model for the mdfriend TUI.
type App struct {
	// Components
	fileTree   *FileTree
	viewer     *Viewer
	backlinks  *BacklinksPanel
	statusBar  *StatusBar
	tagPicker  *TagPicker
	editor     *Editor

	// State
	idx         *index.Index
	focus       FocusPanel
	currentNote string // RelPath of currently viewed note
	tagFilter   string
	width       int
	height      int

	// Config
	workdir     string
	editorCmd   string
}

// NewApp creates a new TUI application.
func NewApp(idx *index.Index, editorCmd string) *App {
	paths := idx.AllPaths()

	app := &App{
		fileTree:  NewFileTree(paths),
		viewer:    NewViewer(),
		backlinks: NewBacklinksPanel(),
		statusBar: NewStatusBar(),
		tagPicker: NewTagPicker(),
		editor:    NewEditor(),
		idx:       idx,
		focus:     FocusTree,
		workdir:   idx.Root(),
		editorCmd: editorCmd,
	}

	app.tagPicker.SetTags(idx.AllTags())
	app.statusBar.SetNoteCount(len(paths))

	return app
}

// Init implements tea.Model.
func (a *App) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model.
func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		a.updateLayout()
		return a, nil

	case tea.KeyMsg:
		return a.handleKey(msg)

	case FileChangedMsg:
		a.handleFileChange(msg.RelPath)
		return a, nil
	}

	// Pass to editor if active
	if a.editor.IsActive() {
		cmd := a.editor.Update(msg)
		return a, cmd
	}

	return a, nil
}

// View implements tea.Model.
func (a *App) View() string {
	if a.width == 0 || a.height == 0 {
		return "Loading..."
	}

	// Layout dimensions
	treeWidth := a.width / 4
	if treeWidth < 20 {
		treeWidth = 20
	}
	contentWidth := a.width - treeWidth - 4 // borders

	mainHeight := a.height - 3 // status bar + header
	backlinkHeight := 7
	viewerHeight := mainHeight - backlinkHeight - 4 // borders

	if viewerHeight < 5 {
		viewerHeight = mainHeight - 2
		backlinkHeight = 0
	}

	// Header
	header := a.renderHeader()

	// Left panel: file tree
	a.fileTree.SetHeight(mainHeight - 2)
	treeContent := a.fileTree.Render(treeWidth - 2)
	treeTitle := " Files "
	if a.tagFilter != "" {
		treeTitle = " Files [#" + a.tagFilter + "] "
	}

	var treePanel string
	if a.focus == FocusTree {
		treePanel = activePanelStyle.
			Width(treeWidth).
			Height(mainHeight).
			Render(treeContent)
	} else {
		treePanel = panelStyle.
			Width(treeWidth).
			Height(mainHeight).
			Render(treeContent)
	}
	// Add title to tree panel border
	treePanel = setBorderTitle(treePanel, treeTitle, a.focus == FocusTree)

	// Right panel: viewer + backlinks
	a.viewer.SetSize(contentWidth-2, viewerHeight)
	viewerContent := a.viewer.Render()
	viewerTitle := " Content "
	if a.currentNote != "" {
		viewerTitle = " " + a.currentNote + " "
	}

	var viewerPanel string
	if a.focus == FocusViewer {
		viewerPanel = activePanelStyle.
			Width(contentWidth).
			Height(viewerHeight).
			Render(viewerContent)
	} else {
		viewerPanel = panelStyle.
			Width(contentWidth).
			Height(viewerHeight).
			Render(viewerContent)
	}
	viewerPanel = setBorderTitle(viewerPanel, viewerTitle, a.focus == FocusViewer)

	// Backlinks panel
	var backlinksPanel string
	if backlinkHeight > 0 {
		a.backlinks.SetSize(contentWidth-2, backlinkHeight-2)
		blContent := a.backlinks.Render()

		if a.focus == FocusBacklinks {
			backlinksPanel = activePanelStyle.
				Width(contentWidth).
				Height(backlinkHeight).
				Render(blContent)
		} else {
			backlinksPanel = panelStyle.
				Width(contentWidth).
				Height(backlinkHeight).
				Render(blContent)
		}
	}

	// Compose right side
	rightSide := viewerPanel
	if backlinksPanel != "" {
		rightSide = lipgloss.JoinVertical(lipgloss.Left, viewerPanel, backlinksPanel)
	}

	// Editor overlay
	if a.editor.IsActive() {
		a.editor.SetSize(contentWidth, viewerHeight+backlinkHeight)
		rightSide = a.editor.View()
	}

	// Main layout
	mainRow := lipgloss.JoinHorizontal(lipgloss.Top, treePanel, rightSide)

	// Status bar
	a.statusBar.SetWidth(a.width)
	statusBar := a.statusBar.Render()

	// Tag picker overlay
	if a.tagPicker.IsActive() {
		overlay := a.tagPicker.Render(a.width, a.height-4)
		// Center the overlay
		return lipgloss.JoinVertical(lipgloss.Left,
			header,
			lipgloss.Place(a.width, mainHeight, lipgloss.Center, lipgloss.Center, overlay),
			statusBar,
		)
	}

	return lipgloss.JoinVertical(lipgloss.Left, header, mainRow, statusBar)
}

func (a *App) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	// Global keys
	switch key {
	case "ctrl+c":
		return a, tea.Quit
	}

	// Editor mode keys
	if a.editor.IsActive() {
		switch key {
		case "esc":
			a.editor.Close()
			a.statusBar.SetMode(ModeNormal)
			return a, nil
		case "ctrl+s":
			a.saveEditor()
			a.editor.Close()
			a.statusBar.SetMode(ModeNormal)
			return a, nil
		default:
			cmd := a.editor.Update(msg)
			return a, cmd
		}
	}

	// Tag picker mode keys
	if a.tagPicker.IsActive() {
		switch key {
		case "esc", "t":
			a.tagPicker.Hide()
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
			a.tagPicker.Hide()
			a.applyTagFilter(tag)
			a.statusBar.SetMode(ModeNormal)
			return a, nil
		}
		return a, nil
	}

	// Normal mode keys
	switch key {
	case "q":
		return a, tea.Quit

	case "tab":
		a.cycleFocus()
		return a, nil

	case "shift+tab":
		a.cycleFocusReverse()
		return a, nil

	case "h", "left":
		if a.focus != FocusTree {
			a.focus = FocusTree
		} else {
			// Collapse folder
			a.fileTree.Toggle()
		}
		return a, nil

	case "l", "right":
		if a.focus == FocusTree {
			node := a.fileTree.SelectedNode()
			if node != nil && node.IsDir {
				a.fileTree.Toggle()
			} else {
				a.focus = FocusViewer
			}
		}
		return a, nil

	case "j", "down":
		a.handleMoveDown()
		return a, nil

	case "k", "up":
		a.handleMoveUp()
		return a, nil

	case "enter":
		return a, a.handleEnter()

	case "e":
		a.openInlineEditor()
		return a, nil

	case "E":
		return a, a.openExternalEditor()

	case "t":
		a.tagPicker.SetTags(a.idx.AllTags())
		a.tagPicker.Show()
		a.statusBar.SetMode(ModeTagPicker)
		return a, nil

	case "n":
		a.statusBar.SetMessage("Create note: use 'touch <path>.md' in workdir")
		return a, nil

	case "r":
		// Refresh index
		a.idx.Build()
		a.refreshTree()
		a.statusBar.SetMessage("Index refreshed")
		return a, nil

	case "G":
		// Jump to bottom of tree
		if a.focus == FocusTree {
			for i := 0; i < len(a.idx.AllPaths()); i++ {
				a.fileTree.MoveDown()
			}
		}
		return a, nil

	case "g":
		// Jump to top of tree
		if a.focus == FocusTree {
			for i := 0; i < len(a.idx.AllPaths()); i++ {
				a.fileTree.MoveUp()
			}
		} else if a.focus == FocusViewer {
			a.viewer.ScrollToTop()
		}
		return a, nil

	case "ctrl+d":
		if a.focus == FocusViewer {
			a.viewer.PageDown()
		}
		return a, nil

	case "ctrl+u":
		if a.focus == FocusViewer {
			a.viewer.PageUp()
		}
		return a, nil
	}

	return a, nil
}

func (a *App) handleMoveDown() {
	switch a.focus {
	case FocusTree:
		a.fileTree.MoveDown()
	case FocusViewer:
		a.viewer.ScrollDown()
	case FocusBacklinks:
		a.backlinks.MoveDown()
	}
}

func (a *App) handleMoveUp() {
	switch a.focus {
	case FocusTree:
		a.fileTree.MoveUp()
	case FocusViewer:
		a.viewer.ScrollUp()
	case FocusBacklinks:
		a.backlinks.MoveUp()
	}
}

func (a *App) handleEnter() tea.Cmd {
	switch a.focus {
	case FocusTree:
		node := a.fileTree.SelectedNode()
		if node == nil {
			return nil
		}
		if node.IsDir {
			a.fileTree.Toggle()
		} else {
			a.openNote(node.RelPath)
		}

	case FocusBacklinks:
		path := a.backlinks.SelectedPath()
		if path != "" {
			a.openNote(path)
			a.fileTree.SelectByPath(path)
			a.focus = FocusTree
		}
	}
	return nil
}

func (a *App) openNote(relPath string) {
	note := a.idx.GetNote(relPath)
	if note == nil {
		return
	}

	a.currentNote = relPath
	a.viewer.SetContent(note.Title, note.Content)
	a.statusBar.SetFilePath(relPath)

	// Update backlinks
	bl := a.idx.Backlinks(strings.TrimSuffix(relPath, ".md"))
	a.backlinks.SetBacklinks(bl)
}

func (a *App) openInlineEditor() {
	if a.currentNote == "" {
		a.statusBar.SetMessage("No note open to edit")
		return
	}

	note := a.idx.GetNote(a.currentNote)
	if note == nil {
		return
	}

	a.editor.Open(a.currentNote, note.Content)
	a.statusBar.SetMode(ModeEdit)
}

func (a *App) openExternalEditor() tea.Cmd {
	if a.currentNote == "" {
		a.statusBar.SetMessage("No note open to edit")
		return nil
	}

	absPath := filepath.Join(a.workdir, a.currentNote)
	editorCmd := a.editorCmd
	if editorCmd == "" {
		editorCmd = "vim"
	}

	c := exec.Command(editorCmd, absPath)
	c.Stdin = os.Stdin
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr

	return tea.ExecProcess(c, func(err error) tea.Msg {
		// After editor closes, reload the file
		if err == nil {
			a.idx.UpdateFile(a.currentNote)
			note := a.idx.GetNote(a.currentNote)
			if note != nil {
				a.viewer.SetContent(note.Title, note.Content)
				bl := a.idx.Backlinks(strings.TrimSuffix(a.currentNote, ".md"))
				a.backlinks.SetBacklinks(bl)
			}
		}
		return nil
	})
}

func (a *App) saveEditor() {
	if !a.editor.IsActive() {
		return
	}

	content := a.editor.Value()
	absPath := filepath.Join(a.workdir, a.editor.FilePath())

	if err := os.WriteFile(absPath, []byte(content), 0644); err != nil {
		a.statusBar.SetMessage(fmt.Sprintf("Save failed: %v", err))
		return
	}

	// Re-index the file
	a.idx.UpdateFile(a.editor.FilePath())

	// Refresh viewer
	note := a.idx.GetNote(a.currentNote)
	if note != nil {
		a.viewer.SetContent(note.Title, note.Content)
		bl := a.idx.Backlinks(strings.TrimSuffix(a.currentNote, ".md"))
		a.backlinks.SetBacklinks(bl)
	}

	a.statusBar.SetMessage("Saved!")
}

func (a *App) applyTagFilter(tag string) {
	a.tagFilter = tag
	a.statusBar.SetTagFilter(tag)
	a.refreshTree()
}

func (a *App) refreshTree() {
	var paths []string
	if a.tagFilter != "" {
		paths = a.idx.NotesWithTag(a.tagFilter)
	} else {
		paths = a.idx.AllPaths()
	}

	a.fileTree.Update(paths)
	a.statusBar.SetNoteCount(len(paths))
}

func (a *App) handleFileChange(relPath string) {
	a.idx.UpdateFile(relPath)
	a.refreshTree()
	a.tagPicker.SetTags(a.idx.AllTags())

	// If the changed file is currently viewed, refresh
	if relPath == a.currentNote {
		note := a.idx.GetNote(relPath)
		if note != nil {
			a.viewer.SetContent(note.Title, note.Content)
			bl := a.idx.Backlinks(strings.TrimSuffix(relPath, ".md"))
			a.backlinks.SetBacklinks(bl)
		}
	}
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

func (a *App) cycleFocusReverse() {
	switch a.focus {
	case FocusTree:
		a.focus = FocusBacklinks
	case FocusViewer:
		a.focus = FocusTree
	case FocusBacklinks:
		a.focus = FocusViewer
	}
}

func (a *App) updateLayout() {
	treeWidth := a.width / 4
	if treeWidth < 20 {
		treeWidth = 20
	}
	contentWidth := a.width - treeWidth - 4
	mainHeight := a.height - 3

	a.fileTree.SetHeight(mainHeight - 2)
	a.viewer.SetSize(contentWidth-2, mainHeight-9)
	a.backlinks.SetSize(contentWidth-2, 5)
	a.editor.SetSize(contentWidth, mainHeight)
	a.statusBar.SetWidth(a.width)
}

func (a *App) renderHeader() string {
	left := titleStyle.Render(" [mdfriend] ") + mutedStyle.Render(a.workdir)
	right := ""
	if a.tagFilter != "" {
		right = activeTagStyle.Render(" #"+a.tagFilter+" ")
	}

	padding := a.width - lipglossWidth(left) - lipglossWidth(right) - 2
	if padding < 0 {
		padding = 0
	}

	return lipgloss.NewStyle().Width(a.width).Render(
		left + strings.Repeat(" ", padding) + right,
	)
}

// setBorderTitle replaces the top border of a panel with a title.
func setBorderTitle(rendered, title string, active bool) string {
	lines := strings.Split(rendered, "\n")
	if len(lines) == 0 {
		return rendered
	}

	titleStyled := mutedStyle.Render(title)
	if active {
		titleStyled = titleStyle.Render(title)
	}

	// Find a good position in the top border to insert title
	topLine := lines[0]
	if len(topLine) > 4 {
		// Replace middle portion of top border with title
		insertPos := 2
		runeTop := []rune(topLine)
		if insertPos+len([]rune(title)) < len(runeTop) {
			// Build new top line
			newTop := string(runeTop[:insertPos]) + titleStyled
			remaining := len(runeTop) - insertPos - len([]rune(title))
			if remaining > 0 {
				newTop += string(runeTop[len(runeTop)-remaining:])
			}
			lines[0] = newTop
		}
	}

	return strings.Join(lines, "\n")
}

// Run starts the TUI application.
func Run(idx *index.Index, editorCmd string) error {
	app := NewApp(idx, editorCmd)
	p := tea.NewProgram(app, tea.WithAltScreen())
	_, err := p.Run()
	return err
}
