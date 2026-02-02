// ABOUTME: Note content viewer component that renders markdown content in the TUI,
// ABOUTME: with syntax highlighting for wiki-links and tags, and vertical scrolling.
package tui

import (
	"regexp"
	"strings"
)

var (
	viewerLinkRe = regexp.MustCompile(`\[\[([^\]]+)\]\]`)
	viewerTagRe  = regexp.MustCompile(`(?:^|\s)(#[a-zA-Z][a-zA-Z0-9_-]*)`)
)

// Viewer renders note content with highlighted links and tags.
type Viewer struct {
	content    string
	lines      []string
	offset     int
	height     int
	width      int
	title      string
}

// NewViewer creates a new content viewer.
func NewViewer() *Viewer {
	return &Viewer{
		height: 20,
		width:  60,
	}
}

// SetContent updates the displayed content.
func (v *Viewer) SetContent(title, content string) {
	v.title = title
	v.content = content
	v.lines = strings.Split(content, "\n")
	v.offset = 0
}

// SetSize updates the viewer dimensions.
func (v *Viewer) SetSize(width, height int) {
	v.width = width
	v.height = height
}

// ScrollUp scrolls the content up.
func (v *Viewer) ScrollUp() {
	if v.offset > 0 {
		v.offset--
	}
}

// ScrollDown scrolls the content down.
func (v *Viewer) ScrollDown() {
	maxOffset := len(v.lines) - v.height
	if maxOffset < 0 {
		maxOffset = 0
	}
	if v.offset < maxOffset {
		v.offset++
	}
}

// PageUp scrolls up by a full page.
func (v *Viewer) PageUp() {
	v.offset -= v.height
	if v.offset < 0 {
		v.offset = 0
	}
}

// PageDown scrolls down by a full page.
func (v *Viewer) PageDown() {
	maxOffset := len(v.lines) - v.height
	if maxOffset < 0 {
		maxOffset = 0
	}
	v.offset += v.height
	if v.offset > maxOffset {
		v.offset = maxOffset
	}
}

// ScrollToTop scrolls to the beginning of content.
func (v *Viewer) ScrollToTop() {
	v.offset = 0
}

// Render returns the styled content string for display.
func (v *Viewer) Render() string {
	if v.content == "" {
		return mutedStyle.Render("  No note selected. Use j/k to navigate, Enter to open.")
	}

	var sb strings.Builder

	end := v.offset + v.height
	if end > len(v.lines) {
		end = len(v.lines)
	}

	visibleLines := v.lines[v.offset:end]

	for i, line := range visibleLines {
		rendered := v.renderLine(line)
		sb.WriteString(rendered)
		if i < len(visibleLines)-1 {
			sb.WriteString("\n")
		}
	}

	// Fill remaining height with empty lines
	for i := len(visibleLines); i < v.height; i++ {
		sb.WriteString("\n")
	}

	return sb.String()
}

// renderLine applies syntax highlighting to a single line.
func (v *Viewer) renderLine(line string) string {
	// Handle headings
	trimmed := strings.TrimSpace(line)
	if strings.HasPrefix(trimmed, "# ") {
		return titleStyle.Render(line)
	}
	if strings.HasPrefix(trimmed, "## ") || strings.HasPrefix(trimmed, "### ") {
		return subtitleStyle.Render(line)
	}

	// Highlight wiki-links
	result := viewerLinkRe.ReplaceAllStringFunc(line, func(match string) string {
		return wikiLinkStyle.Render(match)
	})

	// Highlight tags
	result = viewerTagRe.ReplaceAllStringFunc(result, func(match string) string {
		// Preserve leading whitespace
		trimmed := strings.TrimLeft(match, " \t")
		prefix := match[:len(match)-len(trimmed)]
		return prefix + tagStyle.Render(trimmed)
	})

	// Truncate long lines
	if len(result) > v.width && v.width > 3 {
		// This is imperfect with ANSI codes, but good enough for v1
		result = result[:v.width]
	}

	return result
}

// Content returns the raw content.
func (v *Viewer) Content() string {
	return v.content
}

// Title returns the current note title.
func (v *Viewer) Title() string {
	return v.title
}
