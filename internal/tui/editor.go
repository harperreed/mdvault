// ABOUTME: Inline editor component using bubbletea's textarea for quick note edits,
// ABOUTME: with save/cancel keybindings and content persistence back to the filesystem.
package tui

import (
	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
)

// Editor provides inline markdown editing using a textarea.
type Editor struct {
	textarea textarea.Model
	active   bool
	filePath string
	width    int
	height   int
}

// NewEditor creates a new inline editor component.
func NewEditor() *Editor {
	ta := textarea.New()
	ta.Placeholder = "Start typing..."
	ta.CharLimit = 0 // unlimited
	ta.ShowLineNumbers = true
	ta.SetWidth(60)
	ta.SetHeight(20)

	return &Editor{
		textarea: ta,
		width:    60,
		height:   20,
	}
}

// Open activates the editor with the given content for the given file.
func (e *Editor) Open(filePath, content string) {
	e.filePath = filePath
	e.textarea.SetValue(content)
	e.textarea.Focus()
	e.active = true
}

// Close deactivates the editor.
func (e *Editor) Close() {
	e.active = false
	e.textarea.Blur()
}

// IsActive returns whether the editor is currently open.
func (e *Editor) IsActive() bool {
	return e.active
}

// FilePath returns the path of the file being edited.
func (e *Editor) FilePath() string {
	return e.filePath
}

// Value returns the current editor content.
func (e *Editor) Value() string {
	return e.textarea.Value()
}

// SetSize updates the editor dimensions.
func (e *Editor) SetSize(width, height int) {
	e.width = width
	e.height = height
	e.textarea.SetWidth(width - 4)   // account for border
	e.textarea.SetHeight(height - 2) // account for border
}

// Update handles input for the editor textarea.
func (e *Editor) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	e.textarea, cmd = e.textarea.Update(msg)
	return cmd
}

// View returns the rendered editor view.
func (e *Editor) View() string {
	if !e.active {
		return ""
	}

	content := e.textarea.View()
	return editorBorderStyle.Width(e.width).Render(content)
}
