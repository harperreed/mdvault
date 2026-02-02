// ABOUTME: Root TUI application model that composes file tree, viewer, editor, and backlinks.
// ABOUTME: Handles layout, focus management, and communication with the daemon.
package tui

import (
	"fmt"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/harper/mdfriend/internal/daemon"
	"github.com/harper/mdfriend/internal/domain"
	"github.com/harper/mdfriend/internal/tui/backlinks"
	"github.com/harper/mdfriend/internal/tui/editor"
	"github.com/harper/mdfriend/internal/tui/filetree"
	"github.com/harper/mdfriend/internal/tui/viewer"
)

// Focus represents which panel has focus.
type Focus int

const (
	FocusTree Focus = iota
	FocusViewer
	FocusBacklinks
	FocusEditor
	FocusTagPicker
	FocusNewNote
)

var (
	borderStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("241"))
	activeBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("212"))
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("255")).
			Background(lipgloss.Color("62")).
			Padding(0, 1)
	statusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))
)

// Model is the root TUI model.
type Model struct {
	client     *daemon.Client
	workdir    string
	editorCmd  string

	// Components
	fileTree  filetree.Model
	viewer    viewer.Model
	editor    editor.Model
	backlinks backlinks.Model

	// State
	focus      Focus
	width      int
	height     int
	tags       []string
	activeTag  string
	err        error
	quitting   bool
	newNoteInput string
	statusMsg  string
}

// NewModel creates the root TUI model.
func NewModel(client *daemon.Client, workdir, editorCmd string) Model {
	return Model{
		client:    client,
		workdir:   workdir,
		editorCmd: editorCmd,
		fileTree:  filetree.New(),
		viewer:    viewer.New(),
		editor:    editor.New(editorCmd),
		backlinks: backlinks.New(),
		focus:     FocusTree,
	}
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	return m.loadData
}

// loadData fetches data from the daemon.
func (m Model) loadData() tea.Msg {
	tree, err := m.client.GetFileTree()
	if err != nil {
		return errMsg{err}
	}
	tags, _ := m.client.GetTags()
	return dataLoadedMsg{tree: tree, tags: tags}
}

type dataLoadedMsg struct {
	tree *domain.FileNode
	tags []string
}

type errMsg struct {
	err error
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.updateSizes()
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)

	case dataLoadedMsg:
		m.fileTree.SetTree(msg.tree)
		m.tags = msg.tags
		return m, nil

	case errMsg:
		m.err = msg.err
		return m, nil

	case filetree.SelectedMsg:
		return m.openNote(msg.Path)

	case backlinks.FollowMsg:
		return m.openNote(msg.Path)

	case editor.SaveMsg:
		return m.saveNote(msg.Path, msg.Content)

	case editor.CancelMsg:
		m.focus = FocusViewer
		return m, nil

	case editor.ExternalEditMsg:
		if msg.Err != nil {
			m.statusMsg = fmt.Sprintf("Editor error: %v", msg.Err)
		} else {
			return m.saveNoteFromExternal(msg.Path, msg.Content)
		}
		return m, nil
	}

	// Pass updates to focused component
	return m.updateFocused(msg)
}

// handleKey processes keyboard input based on current focus.
func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	// Global keys
	switch key {
	case "ctrl+c", "q":
		if m.focus != FocusEditor && m.focus != FocusNewNote {
			m.quitting = true
			return m, tea.Quit
		}
	case "tab":
		if m.focus != FocusEditor && m.focus != FocusNewNote {
			m.cycleFocus()
			return m, nil
		}
	case "e":
		if m.focus == FocusTree || m.focus == FocusViewer {
			if m.viewer.Path() != "" {
				m.editor.Open(m.viewer.Path(), m.viewer.Content())
				m.focus = FocusEditor
				return m, nil
			}
		}
	case "E":
		if m.focus == FocusTree || m.focus == FocusViewer {
			if m.viewer.Path() != "" {
				absPath := filepath.Join(m.workdir, m.viewer.Path())
				m.focus = FocusViewer
				return m, editor.OpenExternal(m.editorCmd, absPath)
			}
		}
	case "n":
		if m.focus != FocusEditor && m.focus != FocusNewNote {
			m.focus = FocusNewNote
			m.newNoteInput = ""
			return m, nil
		}
	case "t":
		if m.focus != FocusEditor && m.focus != FocusNewNote {
			m.focus = FocusTagPicker
			return m, nil
		}
	}

	// Tag picker mode
	if m.focus == FocusTagPicker {
		return m.handleTagPicker(msg)
	}

	// New note mode
	if m.focus == FocusNewNote {
		return m.handleNewNote(msg)
	}

	// Pass to focused component
	return m.updateFocused(msg)
}

// handleTagPicker handles keyboard input in tag picker mode.
func (m Model) handleTagPicker(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.activeTag = ""
		m.focus = FocusTree
		return m, m.loadData
	case "1", "2", "3", "4", "5", "6", "7", "8", "9":
		idx := int(msg.String()[0] - '1')
		if idx < len(m.tags) {
			m.activeTag = m.tags[idx]
			m.fileTree.SetTagFilter(m.activeTag)
			m.focus = FocusTree
			return m, m.loadData
		}
	case "0":
		m.activeTag = ""
		m.fileTree.SetTagFilter("")
		m.focus = FocusTree
		return m, m.loadData
	}
	return m, nil
}

// handleNewNote handles keyboard input in new note mode.
func (m Model) handleNewNote(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.focus = FocusTree
		return m, nil
	case "enter":
		if m.newNoteInput != "" {
			path := m.newNoteInput
			if !strings.HasSuffix(path, ".md") {
				path += ".md"
			}
			m.focus = FocusTree
			return m, m.createNote(path)
		}
	case "backspace":
		if len(m.newNoteInput) > 0 {
			m.newNoteInput = m.newNoteInput[:len(m.newNoteInput)-1]
		}
	default:
		if len(msg.String()) == 1 {
			m.newNoteInput += msg.String()
		}
	}
	return m, nil
}

// openNote loads and displays a note.
func (m Model) openNote(path string) (tea.Model, tea.Cmd) {
	note, err := m.client.GetNote(path)
	if err != nil {
		m.statusMsg = fmt.Sprintf("Error: %v", err)
		return m, nil
	}

	m.viewer.SetContent(note.Path, note.Title, note.Content)

	// Load backlinks
	links, _ := m.client.GetBacklinks(path)
	m.backlinks.SetLinks(links)
	m.focus = FocusViewer

	return m, nil
}

// saveNote saves edited content through the daemon.
func (m Model) saveNote(path, content string) (tea.Model, tea.Cmd) {
	if err := m.client.SaveNote(path, content); err != nil {
		m.statusMsg = fmt.Sprintf("Save error: %v", err)
	} else {
		m.statusMsg = "Saved"
		m.viewer.SetContent(path, "", content)
	}
	m.focus = FocusViewer
	return m, m.loadData
}

// saveNoteFromExternal saves content after external editor returns.
func (m Model) saveNoteFromExternal(absPath, content string) (tea.Model, tea.Cmd) {
	relPath, _ := filepath.Rel(m.workdir, absPath)
	if err := m.client.SaveNote(relPath, content); err != nil {
		m.statusMsg = fmt.Sprintf("Save error: %v", err)
	} else {
		m.statusMsg = "Saved (external editor)"
		m.viewer.SetContent(relPath, "", content)
	}
	return m, m.loadData
}

// createNote creates a new note through the daemon.
func (m Model) createNote(path string) tea.Cmd {
	return func() tea.Msg {
		if err := m.client.CreateNote(path); err != nil {
			return errMsg{err}
		}
		return dataLoadedMsg{} // Trigger reload
	}
}

// cycleFocus moves focus to the next panel.
func (m *Model) cycleFocus() {
	switch m.focus {
	case FocusTree:
		m.focus = FocusViewer
	case FocusViewer:
		m.focus = FocusBacklinks
	case FocusBacklinks:
		m.focus = FocusTree
	default:
		m.focus = FocusTree
	}
	m.backlinks.SetFocused(m.focus == FocusBacklinks)
}

// updateFocused passes the message to the focused component.
func (m Model) updateFocused(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch m.focus {
	case FocusTree:
		m.fileTree, cmd = m.fileTree.Update(msg)
	case FocusViewer:
		m.viewer, cmd = m.viewer.Update(msg)
	case FocusBacklinks:
		m.backlinks, cmd = m.backlinks.Update(msg)
	case FocusEditor:
		m.editor, cmd = m.editor.Update(msg)
	}

	return m, cmd
}

// updateSizes recalculates component sizes based on terminal dimensions.
func (m *Model) updateSizes() {
	if m.width == 0 || m.height == 0 {
		return
	}

	// Layout: header (1) + border (2) + content + status (1)
	headerH := 1
	statusH := 1
	contentH := m.height - headerH - statusH - 4 // borders

	treeW := m.width / 4
	mainW := m.width - treeW - 4 // borders

	backlinkH := 5
	viewerH := contentH - backlinkH - 2

	m.fileTree.SetSize(treeW-2, contentH)
	m.viewer.SetSize(mainW-2, viewerH)
	m.editor.SetSize(mainW-2, viewerH)
	m.backlinks.SetSize(mainW-2, backlinkH)
}

// View implements tea.Model.
func (m Model) View() string {
	if m.quitting {
		return ""
	}

	if m.width == 0 {
		return "Loading..."
	}

	// Header
	header := m.renderHeader()

	// Content panels
	content := m.renderContent()

	// Status bar
	status := m.renderStatus()

	return fmt.Sprintf("%s\n%s\n%s", header, content, status)
}

// renderHeader renders the top title bar.
func (m Model) renderHeader() string {
	title := titleStyle.Render("mdfriend")
	path := statusStyle.Render(fmt.Sprintf(" %s", m.workdir))

	tagInfo := ""
	if m.activeTag != "" {
		tagInfo = lipgloss.NewStyle().Foreground(lipgloss.Color("34")).Render(
			fmt.Sprintf(" [tag: #%s]", m.activeTag))
	}

	right := ""
	if len(m.tags) > 0 {
		right = statusStyle.Render(fmt.Sprintf("[%d tags]", len(m.tags)))
	}

	left := title + path + tagInfo
	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 0 {
		gap = 0
	}

	return left + strings.Repeat(" ", gap) + right
}

// renderContent renders the main panel layout.
func (m Model) renderContent() string {
	treeW := m.width/4 - 2
	mainW := m.width - treeW - 6

	// Tree panel
	treeBorder := borderStyle
	if m.focus == FocusTree {
		treeBorder = activeBorderStyle
	}
	treePanel := treeBorder.Width(treeW).Render(m.fileTree.View())

	// Main panel (viewer or editor)
	var mainContent string
	if m.focus == FocusEditor {
		mainContent = m.editor.View()
	} else {
		mainContent = m.viewer.View()
	}

	viewerBorder := borderStyle
	if m.focus == FocusViewer || m.focus == FocusEditor {
		viewerBorder = activeBorderStyle
	}
	viewerPanel := viewerBorder.Width(mainW).Render(mainContent)

	// Backlinks panel
	blBorder := borderStyle
	if m.focus == FocusBacklinks {
		blBorder = activeBorderStyle
	}
	blPanel := blBorder.Width(mainW).Render(m.backlinks.View())

	// Compose main column
	mainColumn := lipgloss.JoinVertical(lipgloss.Left, viewerPanel, blPanel)

	return lipgloss.JoinHorizontal(lipgloss.Top, treePanel, mainColumn)
}

// renderStatus renders the bottom status bar.
func (m Model) renderStatus() string {
	if m.focus == FocusNewNote {
		return statusStyle.Render(fmt.Sprintf("New note: %s█", m.newNoteInput))
	}
	if m.focus == FocusTagPicker {
		var tagList strings.Builder
		tagList.WriteString("Tags: ")
		for i, tag := range m.tags {
			if i < 9 {
				tagList.WriteString(fmt.Sprintf("[%d]#%s ", i+1, tag))
			}
		}
		tagList.WriteString("[0]clear [esc]cancel")
		return statusStyle.Render(tagList.String())
	}
	if m.statusMsg != "" {
		return statusStyle.Render(m.statusMsg)
	}
	if m.focus == FocusEditor {
		return statusStyle.Render("Editing: Ctrl+S save | Esc cancel")
	}
	return statusStyle.Render("j/k navigate | enter open | e edit | E $EDITOR | n new | t tags | tab switch | q quit")
}
