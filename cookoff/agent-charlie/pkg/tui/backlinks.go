// ABOUTME: Backlinks panel component that displays which notes link to the currently
// ABOUTME: viewed note, with navigable selection for jumping to linked notes.
package tui

import (
	"strings"
)

// BacklinksPanel displays backlinks for the current note.
type BacklinksPanel struct {
	backlinks []string
	cursor    int
	height    int
	width     int
	offset    int
}

// NewBacklinksPanel creates a new backlinks panel.
func NewBacklinksPanel() *BacklinksPanel {
	return &BacklinksPanel{
		height: 5,
		width:  40,
	}
}

// SetBacklinks updates the displayed backlinks list.
func (bp *BacklinksPanel) SetBacklinks(links []string) {
	bp.backlinks = links
	bp.cursor = 0
	bp.offset = 0
}

// SetSize updates the panel dimensions.
func (bp *BacklinksPanel) SetSize(width, height int) {
	bp.width = width
	bp.height = height
}

// MoveUp moves the cursor up.
func (bp *BacklinksPanel) MoveUp() {
	if bp.cursor > 0 {
		bp.cursor--
		bp.ensureVisible()
	}
}

// MoveDown moves the cursor down.
func (bp *BacklinksPanel) MoveDown() {
	if bp.cursor < len(bp.backlinks)-1 {
		bp.cursor++
		bp.ensureVisible()
	}
}

// SelectedPath returns the path of the selected backlink.
func (bp *BacklinksPanel) SelectedPath() string {
	if bp.cursor >= 0 && bp.cursor < len(bp.backlinks) {
		return bp.backlinks[bp.cursor]
	}
	return ""
}

// Count returns the number of backlinks.
func (bp *BacklinksPanel) Count() int {
	return len(bp.backlinks)
}

// Render returns the styled string for the backlinks panel.
func (bp *BacklinksPanel) Render() string {
	if len(bp.backlinks) == 0 {
		return mutedStyle.Render("  No backlinks")
	}

	var sb strings.Builder

	header := subtitleStyle.Render("Backlinks:") +
		mutedStyle.Render(" ("+strings.Repeat("", 0)+itoa(len(bp.backlinks))+")")
	sb.WriteString(header)
	sb.WriteString("\n")

	end := bp.offset + bp.height - 1 // -1 for header
	if end > len(bp.backlinks) {
		end = len(bp.backlinks)
	}

	start := bp.offset
	if start >= len(bp.backlinks) {
		start = 0
	}

	for i := start; i < end; i++ {
		link := bp.backlinks[i]
		prefix := "  "
		if i == bp.cursor {
			prefix = "→ "
			link = selectedItemStyle.Render(link)
		} else {
			link = backlinkStyle.Render(link)
		}
		sb.WriteString(prefix + link)
		if i < end-1 {
			sb.WriteString("\n")
		}
	}

	return sb.String()
}

func (bp *BacklinksPanel) ensureVisible() {
	viewHeight := bp.height - 1 // -1 for header
	if viewHeight < 1 {
		viewHeight = 1
	}
	if bp.cursor < bp.offset {
		bp.offset = bp.cursor
	}
	if bp.cursor >= bp.offset+viewHeight {
		bp.offset = bp.cursor - viewHeight + 1
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	result := ""
	for n > 0 {
		result = string(rune('0'+n%10)) + result
		n /= 10
	}
	return result
}
