// ABOUTME: Tag picker overlay component that displays all available tags and allows
// ABOUTME: the user to select one for filtering the file tree view.
package tui

import (
	"fmt"
	"sort"
	"strings"
)

// TagPicker displays a selectable list of tags for filtering.
type TagPicker struct {
	tags     []string
	cursor   int
	active   bool
	selected string // currently active filter
	height   int
	offset   int
}

// NewTagPicker creates a new tag picker.
func NewTagPicker() *TagPicker {
	return &TagPicker{
		height: 10,
	}
}

// SetTags updates the available tags list.
func (tp *TagPicker) SetTags(tags []string) {
	sort.Strings(tags)
	tp.tags = tags
	tp.cursor = 0
	tp.offset = 0
}

// Show activates the tag picker overlay.
func (tp *TagPicker) Show() {
	tp.active = true
	tp.cursor = 0
	tp.offset = 0
}

// Hide deactivates the tag picker overlay.
func (tp *TagPicker) Hide() {
	tp.active = false
}

// IsActive returns whether the tag picker is currently shown.
func (tp *TagPicker) IsActive() bool {
	return tp.active
}

// MoveUp moves the cursor up.
func (tp *TagPicker) MoveUp() {
	if tp.cursor > 0 {
		tp.cursor--
		tp.ensureVisible()
	}
}

// MoveDown moves the cursor down.
func (tp *TagPicker) MoveDown() {
	if tp.cursor < len(tp.tags) {
		tp.cursor++
		tp.ensureVisible()
	}
}

// Select picks the current tag and returns it. Returns empty string
// if "(clear filter)" is selected.
func (tp *TagPicker) Select() string {
	if tp.cursor == 0 {
		tp.selected = ""
		return ""
	}
	if tp.cursor-1 < len(tp.tags) {
		tp.selected = tp.tags[tp.cursor-1]
		return tp.selected
	}
	return ""
}

// Selected returns the currently selected tag filter.
func (tp *TagPicker) Selected() string {
	return tp.selected
}

// ClearSelection removes the active tag filter.
func (tp *TagPicker) ClearSelection() {
	tp.selected = ""
}

// SetHeight sets the visible height.
func (tp *TagPicker) SetHeight(h int) {
	tp.height = h
}

// Render returns the styled tag picker overlay.
func (tp *TagPicker) Render(width, height int) string {
	if !tp.active {
		return ""
	}

	var sb strings.Builder

	// Header
	sb.WriteString(titleStyle.Render("  Select Tag Filter"))
	sb.WriteString("\n")
	sb.WriteString(mutedStyle.Render("  \u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500"))
	sb.WriteString("\n")

	// Items: first item is "clear filter"
	items := make([]string, 0, len(tp.tags)+1)
	items = append(items, "(clear filter)")
	for _, tag := range tp.tags {
		items = append(items, "#"+tag)
	}

	viewHeight := height - 3 // header takes 2 lines + footer
	if viewHeight < 3 {
		viewHeight = 3
	}

	end := tp.offset + viewHeight
	if end > len(items) {
		end = len(items)
	}

	for i := tp.offset; i < end; i++ {
		item := items[i]
		prefix := "  "
		if i == tp.cursor {
			prefix = "\u2192 " // right arrow
			item = selectedItemStyle.Render(item)
		} else if i > 0 && tp.tags[i-1] == tp.selected {
			item = activeTagStyle.Render(item)
		} else {
			item = tagStyle.Render(item)
		}
		sb.WriteString(prefix + item)
		if i < end-1 {
			sb.WriteString("\n")
		}
	}

	content := sb.String()

	// Wrap in a box
	boxWidth := width / 3
	if boxWidth < 25 {
		boxWidth = 25
	}

	return activePanelStyle.Width(boxWidth).Render(content)
}

func (tp *TagPicker) ensureVisible() {
	viewHeight := tp.height - 3
	if viewHeight < 3 {
		viewHeight = 3
	}
	if tp.cursor < tp.offset {
		tp.offset = tp.cursor
	}
	if tp.cursor >= tp.offset+viewHeight {
		tp.offset = tp.cursor - viewHeight + 1
	}
}

// formatCount formats an integer as a string without importing strconv.
func formatCount(n int) string {
	return fmt.Sprintf("%d", n)
}
