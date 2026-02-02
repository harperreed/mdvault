// ABOUTME: File tree TUI component for navigating the note directory structure.
// ABOUTME: Supports expand/collapse, keyboard navigation, and tag filtering.
package filetree

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/harper/mdfriend/internal/domain"
)

var (
	selectedStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212"))
	dirStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("39"))
	fileStyle     = lipgloss.NewStyle()
)

// Model is the file tree component model.
type Model struct {
	root     *domain.FileNode
	items    []flatItem
	cursor   int
	width    int
	height   int
	tagFilter string
}

// flatItem is a flattened representation of a tree node for rendering.
type flatItem struct {
	Node  *domain.FileNode
	Depth int
}

// SelectedMsg is sent when a file is selected (enter pressed).
type SelectedMsg struct {
	Path string
}

// New creates a new file tree Model.
func New() Model {
	return Model{
		items: []flatItem{},
	}
}

// SetTree updates the file tree data.
func (m *Model) SetTree(root *domain.FileNode) {
	m.root = root
	m.rebuild()
}

// SetSize updates the component dimensions.
func (m *Model) SetSize(width, height int) {
	m.width = width
	m.height = height
}

// SetTagFilter sets a tag filter (empty string clears it).
func (m *Model) SetTagFilter(tag string) {
	m.tagFilter = tag
}

// SelectedPath returns the currently highlighted path.
func (m Model) SelectedPath() string {
	if m.cursor >= 0 && m.cursor < len(m.items) {
		return m.items[m.cursor].Node.Path
	}
	return ""
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.items)-1 {
				m.cursor++
			}
		case "enter", "l":
			if m.cursor >= 0 && m.cursor < len(m.items) {
				item := m.items[m.cursor]
				if item.Node.IsDir {
					item.Node.Expanded = !item.Node.Expanded
					m.rebuild()
				} else {
					return m, func() tea.Msg {
						return SelectedMsg{Path: item.Node.Path}
					}
				}
			}
		case "h":
			// Collapse parent directory
			if m.cursor >= 0 && m.cursor < len(m.items) {
				item := m.items[m.cursor]
				if item.Node.IsDir && item.Node.Expanded {
					item.Node.Expanded = false
					m.rebuild()
				}
			}
		}
	}
	return m, nil
}

// View implements tea.Model.
func (m Model) View() string {
	if len(m.items) == 0 {
		return "  (empty)"
	}

	var b strings.Builder
	start := 0
	end := len(m.items)

	// Scroll to keep cursor visible
	if m.height > 0 && end > m.height {
		if m.cursor >= m.height {
			start = m.cursor - m.height + 1
			end = m.cursor + 1
		} else {
			end = m.height
		}
	}

	for i := start; i < end && i < len(m.items); i++ {
		item := m.items[i]
		line := m.renderItem(item, i == m.cursor)
		b.WriteString(line)
		if i < end-1 {
			b.WriteString("\n")
		}
	}

	return b.String()
}

// renderItem renders a single tree item.
func (m Model) renderItem(item flatItem, selected bool) string {
	indent := strings.Repeat("  ", item.Depth)
	var prefix, name string

	if item.Node.IsDir {
		if item.Node.Expanded {
			prefix = "▼ "
		} else {
			prefix = "▶ "
		}
		name = dirStyle.Render(item.Node.Name + "/")
	} else {
		prefix = "  "
		name = fileStyle.Render(item.Node.Name)
	}

	line := fmt.Sprintf("%s%s%s", indent, prefix, name)

	if selected {
		line = selectedStyle.Render("> ") + line
	} else {
		line = "  " + line
	}

	// Truncate to width
	if m.width > 0 && len(line) > m.width {
		line = line[:m.width-1] + "…"
	}

	return line
}

// rebuild flattens the tree based on expanded state.
func (m *Model) rebuild() {
	m.items = nil
	if m.root != nil {
		// Start with root's children (skip root node itself)
		for _, child := range m.root.Children {
			m.flattenNode(child, 0)
		}
	}

	// Clamp cursor
	if m.cursor >= len(m.items) {
		m.cursor = len(m.items) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
}

// flattenNode recursively flattens the tree.
func (m *Model) flattenNode(node *domain.FileNode, depth int) {
	m.items = append(m.items, flatItem{Node: node, Depth: depth})

	if node.IsDir && node.Expanded {
		for _, child := range node.Children {
			m.flattenNode(child, depth+1)
		}
	}
}
