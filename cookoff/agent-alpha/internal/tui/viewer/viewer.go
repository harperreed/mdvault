// ABOUTME: Note content viewer TUI component with wiki-link highlighting.
// ABOUTME: Displays markdown content with clickable links and scroll support.
package viewer

import (
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	linkStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Underline(true)
	tagStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("34"))
	headingStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("255"))
)

// Model is the note viewer component.
type Model struct {
	viewport viewport.Model
	content  string
	title    string
	path     string
	width    int
	height   int
	ready    bool
}

// New creates a new viewer Model.
func New() Model {
	return Model{}
}

// SetContent updates the displayed content.
func (m *Model) SetContent(path, title, content string) {
	m.path = path
	m.title = title
	m.content = content
	if m.ready {
		m.viewport.SetContent(m.renderContent())
		m.viewport.GotoTop()
	}
}

// SetSize updates the component dimensions.
func (m *Model) SetSize(width, height int) {
	m.width = width
	m.height = height
	if !m.ready {
		m.viewport = viewport.New(width, height)
		m.viewport.SetContent(m.renderContent())
		m.ready = true
	} else {
		m.viewport.Width = width
		m.viewport.Height = height
	}
}

// Content returns the raw content.
func (m Model) Content() string {
	return m.content
}

// Path returns the current note path.
func (m Model) Path() string {
	return m.path
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	var cmd tea.Cmd
	if m.ready {
		m.viewport, cmd = m.viewport.Update(msg)
	}
	return m, cmd
}

// View implements tea.Model.
func (m Model) View() string {
	if !m.ready {
		return "Loading..."
	}
	return m.viewport.View()
}

// renderContent applies syntax highlighting to the markdown content.
func (m Model) renderContent() string {
	if m.content == "" {
		return "  Select a note to view"
	}

	var b strings.Builder
	lines := strings.Split(m.content, "\n")

	for _, line := range lines {
		rendered := m.renderLine(line)
		b.WriteString(rendered)
		b.WriteString("\n")
	}

	return b.String()
}

// renderLine applies inline styling to a single line.
func (m Model) renderLine(line string) string {
	// Highlight headings
	if strings.HasPrefix(line, "#") {
		return headingStyle.Render(line)
	}

	// Highlight wiki-links and tags inline
	result := highlightWikiLinks(line)
	result = highlightTags(result)

	return result
}

// highlightWikiLinks wraps [[links]] in styled text.
func highlightWikiLinks(line string) string {
	var result strings.Builder
	i := 0
	for i < len(line) {
		if i+1 < len(line) && line[i] == '[' && line[i+1] == '[' {
			// Find closing ]]
			end := strings.Index(line[i+2:], "]]")
			if end >= 0 {
				linkContent := line[i+2 : i+2+end]
				styled := linkStyle.Render("[[" + linkContent + "]]")
				result.WriteString(styled)
				i = i + 2 + end + 2
				continue
			}
		}
		result.WriteByte(line[i])
		i++
	}
	return result.String()
}

// highlightTags wraps #tags in styled text.
func highlightTags(line string) string {
	var result strings.Builder
	i := 0
	for i < len(line) {
		if line[i] == '#' && (i == 0 || line[i-1] == ' ') {
			// Read the tag
			j := i + 1
			for j < len(line) && isTagChar(line[j]) {
				j++
			}
			if j > i+1 && isLetter(line[i+1]) {
				tag := line[i:j]
				result.WriteString(tagStyle.Render(tag))
				i = j
				continue
			}
		}
		result.WriteByte(line[i])
		i++
	}
	return result.String()
}

func isTagChar(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
		(c >= '0' && c <= '9') || c == '-' || c == '_'
}

func isLetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}
