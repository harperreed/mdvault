// ABOUTME: Visual styling definitions for the TUI using lipgloss.
// ABOUTME: Provides consistent colors, borders, and text styles across all TUI components.
package tui

import "github.com/charmbracelet/lipgloss"

var (
	// Colors
	colorPrimary   = lipgloss.Color("#7C3AED") // Purple
	colorSecondary = lipgloss.Color("#06B6D4") // Cyan
	colorMuted     = lipgloss.Color("#6B7280") // Gray
	colorSuccess   = lipgloss.Color("#10B981") // Green
	colorWarning   = lipgloss.Color("#F59E0B") // Amber
	colorDanger    = lipgloss.Color("#EF4444") // Red
	colorBg        = lipgloss.Color("#1F2937") // Dark gray
	colorBgLight   = lipgloss.Color("#374151") // Lighter gray
	colorFg        = lipgloss.Color("#F9FAFB") // Near white
	colorFgDim     = lipgloss.Color("#9CA3AF") // Dim text

	// Panel styles
	panelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorMuted)

	activePanelStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colorPrimary)

	// Text styles
	titleStyle = lipgloss.NewStyle().
			Foreground(colorPrimary).
			Bold(true)

	subtitleStyle = lipgloss.NewStyle().
			Foreground(colorSecondary)

	mutedStyle = lipgloss.NewStyle().
			Foreground(colorMuted)

	// File tree styles
	selectedItemStyle = lipgloss.NewStyle().
				Foreground(colorFg).
				Background(colorBgLight).
				Bold(true)

	normalItemStyle = lipgloss.NewStyle().
			Foreground(colorFg)

	folderStyle = lipgloss.NewStyle().
			Foreground(colorSecondary).
			Bold(true)

	// Tag styles
	tagStyle = lipgloss.NewStyle().
			Foreground(colorWarning).
			Italic(true)

	activeTagStyle = lipgloss.NewStyle().
			Foreground(colorBg).
			Background(colorWarning).
			Padding(0, 1)

	// Link styles
	wikiLinkStyle = lipgloss.NewStyle().
			Foreground(colorSecondary).
			Underline(true)

	backlinkStyle = lipgloss.NewStyle().
			Foreground(colorSuccess)

	// Status bar
	statusBarStyle = lipgloss.NewStyle().
			Foreground(colorFgDim).
			Background(colorBg).
			Padding(0, 1)

	statusModeStyle = lipgloss.NewStyle().
			Foreground(colorBg).
			Background(colorPrimary).
			Padding(0, 1).
			Bold(true)

	// Editor styles
	editorBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.DoubleBorder()).
				BorderForeground(colorSuccess)

	// Help text
	helpStyle = lipgloss.NewStyle().
			Foreground(colorFgDim)
)
