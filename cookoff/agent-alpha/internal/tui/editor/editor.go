// ABOUTME: Inline editor TUI component for quick note editing.
// ABOUTME: Wraps bubbletea textarea with save/cancel keybindings and $EDITOR shell-out.
package editor

import (
	"os"
	"os/exec"

	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
)

// SaveMsg is emitted when the user saves their edit.
type SaveMsg struct {
	Path    string
	Content string
}

// CancelMsg is emitted when the user cancels editing.
type CancelMsg struct{}

// ExternalEditMsg is emitted when external editor completes.
type ExternalEditMsg struct {
	Path    string
	Content string
	Err     error
}

// Model is the inline editor component.
type Model struct {
	textarea    textarea.Model
	path        string
	active      bool
	width       int
	height      int
	editorCmd   string
}

// New creates a new editor Model.
func New(editorCmd string) Model {
	ta := textarea.New()
	ta.Placeholder = "Start typing..."
	ta.ShowLineNumbers = true

	return Model{
		textarea:  ta,
		editorCmd: editorCmd,
	}
}

// SetSize updates the component dimensions.
func (m *Model) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.textarea.SetWidth(width)
	m.textarea.SetHeight(height)
}

// Open starts editing the given content.
func (m *Model) Open(path, content string) {
	m.path = path
	m.textarea.SetValue(content)
	m.textarea.Focus()
	m.active = true
}

// Close deactivates the editor.
func (m *Model) Close() {
	m.textarea.Blur()
	m.active = false
}

// IsActive returns whether the editor is currently active.
func (m Model) IsActive() bool {
	return m.active
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	if !m.active {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+s":
			// Save and close
			content := m.textarea.Value()
			m.Close()
			return m, func() tea.Msg {
				return SaveMsg{Path: m.path, Content: content}
			}
		case "esc":
			// Cancel without saving
			m.Close()
			return m, func() tea.Msg {
				return CancelMsg{}
			}
		}
	}

	var cmd tea.Cmd
	m.textarea, cmd = m.textarea.Update(msg)
	return m, cmd
}

// View implements tea.Model.
func (m Model) View() string {
	if !m.active {
		return ""
	}
	return m.textarea.View()
}

// OpenExternal launches $EDITOR for the given file path.
// Returns a tea.Cmd that will emit ExternalEditMsg when done.
func OpenExternal(editorCmd, filePath string) tea.Cmd {
	return tea.ExecProcess(buildEditorCmd(editorCmd, filePath), func(err error) tea.Msg {
		// Read the file content after editor closes
		content, readErr := os.ReadFile(filePath)
		if readErr != nil && err == nil {
			err = readErr
		}
		return ExternalEditMsg{
			Path:    filePath,
			Content: string(content),
			Err:     err,
		}
	})
}

// buildEditorCmd creates the exec.Cmd for the external editor.
func buildEditorCmd(editorCmd, filePath string) *exec.Cmd {
	if editorCmd == "" {
		editorCmd = "vim"
	}
	return exec.Command(editorCmd, filePath)
}
