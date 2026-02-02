// ABOUTME: Status bar component rendered at the bottom of the TUI, showing the current
// ABOUTME: mode, active tag filter, file count, and contextual help text.
package tui

import (
	"strings"
)

// Mode represents the current interaction mode of the TUI.
type Mode int

const (
	ModeNormal Mode = iota
	ModeEdit
	ModeTagPicker
	ModeCreateNote
)

// StatusBar renders the bottom status line.
type StatusBar struct {
	mode      Mode
	tagFilter string
	noteCount int
	filePath  string
	width     int
	message   string
}

// NewStatusBar creates a new status bar.
func NewStatusBar() *StatusBar {
	return &StatusBar{
		mode: ModeNormal,
	}
}

// SetMode updates the current mode display.
func (sb *StatusBar) SetMode(mode Mode) {
	sb.mode = mode
}

// SetTagFilter updates the active tag filter display.
func (sb *StatusBar) SetTagFilter(tag string) {
	sb.tagFilter = tag
}

// SetNoteCount updates the total note count.
func (sb *StatusBar) SetNoteCount(count int) {
	sb.noteCount = count
}

// SetFilePath updates the current file path display.
func (sb *StatusBar) SetFilePath(path string) {
	sb.filePath = path
}

// SetWidth updates the status bar width.
func (sb *StatusBar) SetWidth(w int) {
	sb.width = w
}

// SetMessage sets a temporary message to display.
func (sb *StatusBar) SetMessage(msg string) {
	sb.message = msg
}

// ClearMessage clears the temporary message.
func (sb *StatusBar) ClearMessage() {
	sb.message = ""
}

// Render returns the styled status bar string.
func (sb *StatusBar) Render() string {
	// Mode indicator
	modeText := ""
	switch sb.mode {
	case ModeNormal:
		modeText = " NORMAL "
	case ModeEdit:
		modeText = " EDIT "
	case ModeTagPicker:
		modeText = " TAGS "
	case ModeCreateNote:
		modeText = " CREATE "
	}
	modeRendered := statusModeStyle.Render(modeText)

	// Left section: mode + file path
	leftParts := []string{modeRendered}
	if sb.filePath != "" {
		leftParts = append(leftParts, " "+sb.filePath)
	}
	left := strings.Join(leftParts, "")

	// Right section: tag filter + note count + help
	var rightParts []string
	if sb.tagFilter != "" {
		rightParts = append(rightParts, activeTagStyle.Render("#"+sb.tagFilter))
	}
	rightParts = append(rightParts, mutedStyle.Render(itoa(sb.noteCount)+" notes"))
	right := strings.Join(rightParts, " ")

	// Message overrides center
	if sb.message != "" {
		center := " " + sb.message + " "
		return sb.buildBar(left, center, right)
	}

	// Help text in center
	help := helpStyle.Render(sb.helpText())

	return sb.buildBar(left, help, right)
}

func (sb *StatusBar) buildBar(left, center, right string) string {
	// Calculate available space (rough, ignoring ANSI codes)
	totalWidth := sb.width
	if totalWidth < 40 {
		totalWidth = 80
	}

	// Simple layout: left + padding + center + padding + right
	content := left + "  " + center
	paddingNeeded := totalWidth - lipglossWidth(content) - lipglossWidth(right) - 2
	if paddingNeeded < 1 {
		paddingNeeded = 1
	}

	return statusBarStyle.Width(totalWidth).Render(
		left + "  " + center + strings.Repeat(" ", paddingNeeded) + right,
	)
}

func (sb *StatusBar) helpText() string {
	switch sb.mode {
	case ModeNormal:
		return "j/k:nav  enter:open  e:edit  E:$EDITOR  t:tags  n:new  q:quit"
	case ModeEdit:
		return "Ctrl+S:save  Esc:cancel"
	case ModeTagPicker:
		return "j/k:nav  enter:select  Esc:close"
	case ModeCreateNote:
		return "Enter:create  Esc:cancel"
	default:
		return ""
	}
}

// lipglossWidth attempts to estimate the visual width, ignoring ANSI codes.
func lipglossWidth(s string) int {
	// Strip ANSI escape sequences for width calculation
	inEscape := false
	width := 0
	for _, r := range s {
		if r == '\x1b' {
			inEscape = true
			continue
		}
		if inEscape {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEscape = false
			}
			continue
		}
		width++
	}
	return width
}
