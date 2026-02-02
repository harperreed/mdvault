// ABOUTME: TUI model/state for the bubbletea application. Defines the main
// ABOUTME: model struct, all view modes, and the tea.Model interface methods.
package main

import (
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
)

// ViewMode determines which panel is active
type ViewMode int

const (
	ModeTree ViewMode = iota
	ModeContent
	ModeEdit
	ModeTagPicker
	ModeNewNote
)

// FlatNode is a flattened tree node for display
type FlatNode struct {
	TreeNode
	Depth int
}

// Model is the main TUI state
type Model struct {
	// Config
	cfg     Config
	workdir string

	// Index (embedded, runs in same process)
	idx *Index

	// UI state
	mode       ViewMode
	width      int
	height     int
	treeWidth  int
	err        error

	// Tree state
	tree       []FlatNode
	treeCursor int
	treeScroll int

	// Content state
	currentNote *Note
	contentScroll int

	// Edit state
	editArea textarea.Model
	editDirty bool

	// Tag picker state
	allTags       []string
	tagCursor     int
	activeTagFilter string

	// New note state
	newNotePath string
	newNoteInput textarea.Model

	// Status message
	statusMsg string
}

func NewModel(cfg Config) Model {
	workdir := ExpandPath(cfg.Workdir.Path)
	idx := NewIndex(workdir)

	ta := textarea.New()
	ta.Placeholder = "Start typing..."
	ta.CharLimit = 0 // unlimited

	noteInput := textarea.New()
	noteInput.Placeholder = "path/to/note.md"
	noteInput.CharLimit = 256
	noteInput.SetHeight(1)

	m := Model{
		cfg:       cfg,
		workdir:   workdir,
		idx:       idx,
		mode:      ModeTree,
		treeWidth: 30,
		editArea:  ta,
		newNoteInput: noteInput,
	}

	return m
}

// Init initializes the model
func (m Model) Init() tea.Cmd {
	return func() tea.Msg {
		if err := m.idx.BuildFromDisk(); err != nil {
			return errMsg{err}
		}
		return indexBuiltMsg{}
	}
}

type indexBuiltMsg struct{}
type errMsg struct{ err error }
type fileSavedMsg struct{ path string }
type editorDoneMsg struct{ path string }

// Update handles messages
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.editArea.SetWidth(m.width - m.treeWidth - 4)
		m.editArea.SetHeight(m.height - 6)
		return m, nil

	case indexBuiltMsg:
		m.rebuildFlatTree()
		m.statusMsg = "index built"
		return m, nil

	case errMsg:
		m.err = msg.err
		m.statusMsg = "error: " + msg.err.Error()
		return m, nil

	case fileSavedMsg:
		m.statusMsg = "saved: " + msg.path
		m.mode = ModeContent
		m.idx.UpdateNote(msg.path)
		m.rebuildFlatTree()
		m.currentNote = m.idx.GetNote(msg.path)
		return m, nil

	case editorDoneMsg:
		m.idx.UpdateNote(msg.path)
		m.currentNote = m.idx.GetNote(msg.path)
		m.statusMsg = "editor closed: " + msg.path
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	// Pass to textarea if in edit mode
	if m.mode == ModeEdit {
		var cmd tea.Cmd
		m.editArea, cmd = m.editArea.Update(msg)
		return m, cmd
	}
	if m.mode == ModeNewNote {
		var cmd tea.Cmd
		m.newNoteInput, cmd = m.newNoteInput.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m *Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	// Global keys
	switch key {
	case "ctrl+c", "q":
		if m.mode == ModeEdit || m.mode == ModeTagPicker || m.mode == ModeNewNote {
			m.mode = ModeTree
			return m, nil
		}
		return m, tea.Quit
	}

	switch m.mode {
	case ModeTree:
		return m.handleTreeKey(key)
	case ModeContent:
		return m.handleContentKey(key)
	case ModeEdit:
		return m.handleEditKey(key, msg)
	case ModeTagPicker:
		return m.handleTagPickerKey(key)
	case ModeNewNote:
		return m.handleNewNoteKey(key, msg)
	}

	return m, nil
}

func (m *Model) handleTreeKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "j", "down":
		if m.treeCursor < len(m.tree)-1 {
			m.treeCursor++
			m.ensureTreeVisible()
		}
	case "k", "up":
		if m.treeCursor > 0 {
			m.treeCursor--
			m.ensureTreeVisible()
		}
	case "enter", "l", "right":
		if m.treeCursor < len(m.tree) {
			node := m.tree[m.treeCursor]
			if node.IsDir {
				// Toggle expand (rebuild tree)
				m.toggleDir(node.Name)
			} else {
				m.currentNote = m.idx.GetNote(node.RelPath)
				m.mode = ModeContent
				m.contentScroll = 0
			}
		}
	case "t":
		m.allTags = m.idx.AllTags()
		m.tagCursor = 0
		m.mode = ModeTagPicker
	case "n":
		m.mode = ModeNewNote
		m.newNoteInput.Reset()
		m.newNoteInput.Focus()
		return m, nil
	case "tab":
		if m.currentNote != nil {
			m.mode = ModeContent
		}
	}
	return m, nil
}

func (m *Model) handleContentKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "j", "down":
		m.contentScroll++
	case "k", "up":
		if m.contentScroll > 0 {
			m.contentScroll--
		}
	case "h", "left", "tab":
		m.mode = ModeTree
	case "e":
		// Inline edit
		if m.currentNote != nil {
			m.editArea.SetValue(m.currentNote.Content)
			m.editArea.Focus()
			m.mode = ModeEdit
			return m, nil
		}
	case "E":
		// $EDITOR
		if m.currentNote != nil {
			return m, m.openInEditor(m.currentNote.RelPath)
		}
	case "enter":
		// Follow wiki-link under cursor (simplified: follow first link)
		if m.currentNote != nil && len(m.currentNote.Links) > 0 {
			resolved := m.idx.ResolveWikiLink(m.currentNote.Links[0])
			if note := m.idx.GetNote(resolved); note != nil {
				m.currentNote = note
				m.contentScroll = 0
			}
		}
	}
	return m, nil
}

func (m *Model) handleEditKey(key string, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key {
	case "esc":
		// Save and exit edit mode
		if m.currentNote != nil {
			content := m.editArea.Value()
			path := m.currentNote.RelPath
			return m, func() tea.Msg {
				absPath := m.workdir + "/" + path
				if err := os.WriteFile(absPath, []byte(content), 0o644); err != nil {
					return errMsg{err}
				}
				return fileSavedMsg{path: path}
			}
		}
		m.mode = ModeContent
		return m, nil
	case "ctrl+c":
		m.mode = ModeContent
		return m, nil
	default:
		var cmd tea.Cmd
		m.editArea, cmd = m.editArea.Update(msg)
		return m, cmd
	}
}

func (m *Model) handleTagPickerKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "j", "down":
		if m.tagCursor < len(m.allTags)-1 {
			m.tagCursor++
		}
	case "k", "up":
		if m.tagCursor > 0 {
			m.tagCursor--
		}
	case "enter":
		if m.tagCursor < len(m.allTags) {
			m.activeTagFilter = m.allTags[m.tagCursor]
			m.rebuildFlatTree()
			m.mode = ModeTree
			m.treeCursor = 0
		}
	case "esc", "q":
		m.activeTagFilter = ""
		m.rebuildFlatTree()
		m.mode = ModeTree
	}
	return m, nil
}

func (m *Model) handleNewNoteKey(key string, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key {
	case "enter":
		path := strings.TrimSpace(m.newNoteInput.Value())
		if path == "" {
			m.mode = ModeTree
			return m, nil
		}
		if !strings.HasSuffix(path, ".md") {
			path += ".md"
		}
		// Create the file
		title := strings.TrimSuffix(strings.Replace(path, "/", " - ", -1), ".md")
		content := "# " + title + "\n\n"
		return m, func() tea.Msg {
			absPath := m.workdir + "/" + path
			dir := absPath[:strings.LastIndex(absPath, "/")]
			os.MkdirAll(dir, 0o755)
			if err := os.WriteFile(absPath, []byte(content), 0o644); err != nil {
				return errMsg{err}
			}
			return fileSavedMsg{path: path}
		}
	case "esc":
		m.mode = ModeTree
		return m, nil
	default:
		var cmd tea.Cmd
		m.newNoteInput, cmd = m.newNoteInput.Update(msg)
		return m, cmd
	}
}

func (m *Model) openInEditor(relPath string) tea.Cmd {
	absPath := m.workdir + "/" + relPath
	editor := m.cfg.Editor.Command
	c := execCommand(editor, absPath)
	return tea.ExecProcess(c, func(err error) tea.Msg {
		return editorDoneMsg{path: relPath}
	})
}

func (m *Model) rebuildFlatTree() {
	var tree []TreeNode
	if m.activeTagFilter != "" {
		// Show only notes with the active tag
		notes := m.idx.NotesWithTag(m.activeTagFilter)
		for _, n := range notes {
			tree = append(tree, TreeNode{
				Name:    n.RelPath,
				RelPath: n.RelPath,
			})
		}
	} else {
		tree = m.idx.FileTree()
	}
	m.tree = flattenTree(tree, 0)
}

func flattenTree(nodes []TreeNode, depth int) []FlatNode {
	var result []FlatNode
	for _, n := range nodes {
		result = append(result, FlatNode{TreeNode: n, Depth: depth})
		if n.IsDir && n.Expanded {
			result = append(result, flattenTree(n.Children, depth+1)...)
		}
	}
	return result
}

func (m *Model) toggleDir(name string) {
	// Simple toggle — rebuild from index with toggled state
	// For v1, directories are always expanded
	m.rebuildFlatTree()
}

func (m *Model) ensureTreeVisible() {
	viewHeight := m.height - 4
	if viewHeight < 1 {
		viewHeight = 20
	}
	if m.treeCursor < m.treeScroll {
		m.treeScroll = m.treeCursor
	}
	if m.treeCursor >= m.treeScroll+viewHeight {
		m.treeScroll = m.treeCursor - viewHeight + 1
	}
}
