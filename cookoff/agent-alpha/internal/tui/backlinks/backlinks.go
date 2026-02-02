// ABOUTME: Backlinks panel TUI component showing notes that link to the current note.
// ABOUTME: Displays a scrollable list of backlink paths with selection support.
package backlinks

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	headerStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("241"))
	linkStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("212"))
	activeStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212"))
)

// FollowMsg is emitted when a backlink is selected.
type FollowMsg struct {
	Path string
}

// Model is the backlinks panel component.
type Model struct {
	links   []string
	cursor  int
	focused bool
	width   int
	height  int
}

// New creates a new backlinks Model.
func New() Model {
	return Model{}
}

// SetLinks updates the displayed backlinks.
func (m *Model) SetLinks(links []string) {
	m.links = links
	m.cursor = 0
}

// SetSize updates the component dimensions.
func (m *Model) SetSize(width, height int) {
	m.width = width
	m.height = height
}

// SetFocused sets whether this component has focus.
func (m *Model) SetFocused(focused bool) {
	m.focused = focused
}

// IsFocused returns whether the component has focus.
func (m Model) IsFocused() bool {
	return m.focused
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	if !m.focused || len(m.links) == 0 {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.links)-1 {
				m.cursor++
			}
		case "enter":
			if m.cursor >= 0 && m.cursor < len(m.links) {
				path := m.links[m.cursor]
				return m, func() tea.Msg {
					return FollowMsg{Path: path}
				}
			}
		}
	}

	return m, nil
}

// View implements tea.Model.
func (m Model) View() string {
	var b strings.Builder

	header := headerStyle.Render("Backlinks:")
	b.WriteString(header)
	b.WriteString("\n")

	if len(m.links) == 0 {
		b.WriteString("  (none)")
		return b.String()
	}

	maxShow := m.height - 1 // Account for header
	if maxShow <= 0 {
		maxShow = len(m.links)
	}

	start := 0
	if m.cursor >= maxShow {
		start = m.cursor - maxShow + 1
	}

	for i := start; i < len(m.links) && i < start+maxShow; i++ {
		var line string
		if i == m.cursor && m.focused {
			line = activeStyle.Render(fmt.Sprintf("  > %s", m.links[i]))
		} else {
			line = linkStyle.Render(fmt.Sprintf("    %s", m.links[i]))
		}
		b.WriteString(line)
		if i < start+maxShow-1 && i < len(m.links)-1 {
			b.WriteString("\n")
		}
	}

	return b.String()
}
