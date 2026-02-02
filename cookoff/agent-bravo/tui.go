// ABOUTME: Bubbletea TUI rendering. Draws the file tree, content pane, backlinks
// ABOUTME: panel, tag filter, and status bar using lipgloss for styling.
package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205"))

	treeItemStyle = lipgloss.NewStyle().
			PaddingLeft(1)

	selectedStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("236")).
			Foreground(lipgloss.Color("229")).
			Bold(true).
			PaddingLeft(1)

	dirStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("39")).
			Bold(true)

	contentStyle = lipgloss.NewStyle().
			PaddingLeft(1).
			PaddingRight(1)

	backlinkStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("243"))

	statusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			Background(lipgloss.Color("235")).
			Padding(0, 1)

	tagStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("178"))

	borderStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("240"))
)

// View renders the TUI
func (m Model) View() string {
	if m.width == 0 {
		return "loading..."
	}

	switch m.mode {
	case ModeEdit:
		return m.viewEdit()
	case ModeTagPicker:
		return m.viewTagPicker()
	case ModeNewNote:
		return m.viewNewNote()
	default:
		return m.viewMain()
	}
}

func (m Model) viewMain() string {
	// Header
	header := m.renderHeader()

	// Calculate dimensions
	contentWidth := m.width - m.treeWidth - 3
	if contentWidth < 20 {
		contentWidth = 20
	}
	bodyHeight := m.height - 3 // header + status

	// Tree panel
	treePanel := m.renderTree(bodyHeight)

	// Content + backlinks panel
	contentPanel := m.renderContent(contentWidth, bodyHeight)

	// Combine panels
	body := lipgloss.JoinHorizontal(
		lipgloss.Top,
		treePanel,
		" ",
		contentPanel,
	)

	// Status bar
	status := m.renderStatus()

	return lipgloss.JoinVertical(lipgloss.Left, header, body, status)
}

func (m Model) renderHeader() string {
	title := titleStyle.Render("[mdfriend]")
	path := " " + m.workdir
	tagInfo := ""
	if m.activeTagFilter != "" {
		tagInfo = tagStyle.Render(" [tag: #" + m.activeTagFilter + "]")
	}
	return title + path + tagInfo + "\n"
}

func (m Model) renderTree(height int) string {
	if height < 1 {
		height = 10
	}

	var lines []string
	visibleStart := m.treeScroll
	visibleEnd := visibleStart + height
	if visibleEnd > len(m.tree) {
		visibleEnd = len(m.tree)
	}

	for i := visibleStart; i < visibleEnd; i++ {
		node := m.tree[i]
		indent := strings.Repeat("  ", node.Depth)

		var line string
		if node.IsDir {
			prefix := "v "
			if !node.Expanded {
				prefix = "> "
			}
			line = indent + dirStyle.Render(prefix+node.Name+"/")
		} else {
			line = indent + node.Name
		}

		// Truncate to tree width
		if len(line) > m.treeWidth-2 {
			line = line[:m.treeWidth-5] + "..."
		}

		// Pad to tree width
		for len(line) < m.treeWidth-2 {
			line += " "
		}

		if i == m.treeCursor {
			lines = append(lines, selectedStyle.Render(line))
		} else {
			lines = append(lines, treeItemStyle.Render(line))
		}
	}

	// Pad remaining height
	for len(lines) < height {
		lines = append(lines, strings.Repeat(" ", m.treeWidth))
	}

	return strings.Join(lines, "\n")
}

func (m Model) renderContent(width, height int) string {
	if m.currentNote == nil {
		help := contentStyle.Render("No note selected.\n\n" +
			"Keys:\n" +
			"  j/k    - navigate tree\n" +
			"  enter  - open note\n" +
			"  e      - inline edit\n" +
			"  E      - open in $EDITOR\n" +
			"  n      - new note\n" +
			"  t      - filter by tag\n" +
			"  tab    - switch panels\n" +
			"  q      - quit")
		return help
	}

	// Split height: content gets 70%, backlinks get 30%
	backlinkHeight := height / 4
	if backlinkHeight < 3 {
		backlinkHeight = 3
	}
	contentHeight := height - backlinkHeight - 1

	// Render content
	lines := strings.Split(m.currentNote.Content, "\n")
	visibleEnd := m.contentScroll + contentHeight
	if visibleEnd > len(lines) {
		visibleEnd = len(lines)
	}
	visibleStart := m.contentScroll
	if visibleStart > len(lines) {
		visibleStart = len(lines)
	}

	var contentLines []string
	for i := visibleStart; i < visibleEnd; i++ {
		line := lines[i]
		// Highlight wiki-links
		line = highlightWikiLinks(line)
		// Highlight tags
		line = highlightTags(line)
		if len(line) > width-2 {
			line = line[:width-5] + "..."
		}
		contentLines = append(contentLines, line)
	}
	for len(contentLines) < contentHeight {
		contentLines = append(contentLines, "")
	}

	content := contentStyle.Render(strings.Join(contentLines, "\n"))

	// Render backlinks
	backlinks := m.idx.GetBacklinks(m.currentNote.RelPath)
	var blLines []string
	blLines = append(blLines, backlinkStyle.Render("--- Backlinks ---"))
	if len(backlinks) == 0 {
		blLines = append(blLines, backlinkStyle.Render("  (none)"))
	} else {
		for _, bl := range backlinks {
			if len(blLines) >= backlinkHeight {
				break
			}
			blLines = append(blLines, backlinkStyle.Render("  <- "+bl))
		}
	}

	backlinkPanel := strings.Join(blLines, "\n")

	return lipgloss.JoinVertical(lipgloss.Left, content, backlinkPanel)
}

func (m Model) renderStatus() string {
	left := ""
	switch m.mode {
	case ModeTree:
		left = "TREE"
	case ModeContent:
		left = "VIEW"
	case ModeEdit:
		left = "EDIT"
	}

	noteCount := len(m.idx.AllNotes())
	right := fmt.Sprintf("%d notes", noteCount)
	if m.statusMsg != "" {
		right = m.statusMsg
	}

	gap := m.width - len(left) - len(right) - 4
	if gap < 0 {
		gap = 0
	}

	bar := left + strings.Repeat(" ", gap) + right
	return statusStyle.Render(bar)
}

func (m Model) viewEdit() string {
	header := titleStyle.Render("[EDIT] ") + m.currentNote.RelPath + " (ESC to save, Ctrl+C to cancel)\n"
	return header + m.editArea.View()
}

func (m Model) viewTagPicker() string {
	var lines []string
	lines = append(lines, titleStyle.Render("[Tag Filter]")+" (enter to select, esc to clear)\n")

	for i, tag := range m.allTags {
		prefix := "  "
		if i == m.tagCursor {
			prefix = "> "
			lines = append(lines, selectedStyle.Render(prefix+"#"+tag))
		} else {
			lines = append(lines, treeItemStyle.Render(prefix+"#"+tag))
		}
	}

	if len(m.allTags) == 0 {
		lines = append(lines, "  (no tags found)")
	}

	return strings.Join(lines, "\n")
}

func (m Model) viewNewNote() string {
	header := titleStyle.Render("[New Note]") + " Enter path (relative to workdir):\n\n"
	return header + m.newNoteInput.View() + "\n\n(enter to create, esc to cancel)"
}

func highlightWikiLinks(line string) string {
	return wikiLinkRe.ReplaceAllStringFunc(line, func(match string) string {
		return lipgloss.NewStyle().Foreground(lipgloss.Color("39")).Render(match)
	})
}

func highlightTags(line string) string {
	return tagRe.ReplaceAllStringFunc(line, func(match string) string {
		return tagStyle.Render(match)
	})
}
