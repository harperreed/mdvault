// ABOUTME: Tests for the viewer component covering content display, scrolling,
// ABOUTME: and syntax highlighting for headings, wiki-links, and tags.
package tui

import (
	"strings"
	"testing"
)

func TestViewerEmptyContent(t *testing.T) {
	v := NewViewer()
	rendered := v.Render()
	if rendered == "" {
		t.Error("expected placeholder message for empty viewer")
	}
	if !strings.Contains(rendered, "No note selected") {
		t.Error("expected placeholder text to mention no note selected")
	}
}

func TestViewerSetContent(t *testing.T) {
	v := NewViewer()
	v.SetContent("test.md", "Test Note", "# Test Note\n\nHello world\n")

	if v.Path() != "test.md" {
		t.Errorf("expected path test.md, got %q", v.Path())
	}
	if v.Title() != "Test Note" {
		t.Errorf("expected title Test Note, got %q", v.Title())
	}
	if v.Content() != "# Test Note\n\nHello world\n" {
		t.Errorf("unexpected content: %q", v.Content())
	}
}

func TestViewerScrollDown(t *testing.T) {
	v := NewViewer()
	v.SetSize(40, 3) // only 3 lines visible

	lines := make([]string, 10)
	for i := range lines {
		lines[i] = "line " + formatCount(i)
	}
	v.SetContent("test.md", "Test", strings.Join(lines, "\n"))

	v.ScrollDown()
	rendered := v.Render()
	if strings.Contains(rendered, "line 0") {
		t.Error("expected line 0 to scroll out of view")
	}
}

func TestViewerScrollUp(t *testing.T) {
	v := NewViewer()
	v.SetSize(40, 3)

	lines := make([]string, 10)
	for i := range lines {
		lines[i] = "line " + formatCount(i)
	}
	v.SetContent("test.md", "Test", strings.Join(lines, "\n"))

	// Scroll down first
	v.ScrollDown()
	v.ScrollDown()

	// Now scroll back up
	v.ScrollUp()
	// Should be at offset 1 now
	rendered := v.Render()
	if strings.Contains(rendered, "line 0") {
		t.Error("expected line 0 to still be scrolled out")
	}
}

func TestViewerScrollUpBoundary(t *testing.T) {
	v := NewViewer()
	v.SetContent("test.md", "Test", "line 1\nline 2")

	// Should not scroll above 0
	v.ScrollUp()
	v.ScrollUp()
	// Should not panic or go negative
}

func TestViewerPageDown(t *testing.T) {
	v := NewViewer()
	v.SetSize(40, 5)

	lines := make([]string, 20)
	for i := range lines {
		lines[i] = "line " + formatCount(i)
	}
	v.SetContent("test.md", "Test", strings.Join(lines, "\n"))

	v.PageDown()
	rendered := v.Render()
	// After page down, line 0 should not be visible
	if strings.Contains(rendered, "line 0") {
		t.Error("expected page down to scroll past line 0")
	}
}

func TestViewerPageUp(t *testing.T) {
	v := NewViewer()
	v.SetSize(40, 5)

	lines := make([]string, 20)
	for i := range lines {
		lines[i] = "line " + formatCount(i)
	}
	v.SetContent("test.md", "Test", strings.Join(lines, "\n"))

	v.PageDown()
	v.PageUp()
	rendered := v.Render()
	// Should be back at the top
	if !strings.Contains(rendered, "line 0") {
		t.Error("expected page up to return to top")
	}
}

func TestViewerScrollToTop(t *testing.T) {
	v := NewViewer()
	v.SetSize(40, 5)

	lines := make([]string, 20)
	for i := range lines {
		lines[i] = "line " + formatCount(i)
	}
	v.SetContent("test.md", "Test", strings.Join(lines, "\n"))

	v.PageDown()
	v.PageDown()
	v.ScrollToTop()
	rendered := v.Render()
	if !strings.Contains(rendered, "line 0") {
		t.Error("expected scroll to top to show line 0")
	}
}

func TestViewerRenderLine(t *testing.T) {
	v := NewViewer()
	v.SetSize(80, 20)

	// Test heading rendering
	v.SetContent("test.md", "Test", "# Heading 1\n## Heading 2\n### Heading 3\nNormal text")

	rendered := v.Render()
	if rendered == "" {
		t.Error("expected non-empty render")
	}
}

func TestViewerHighlightsWikiLinks(t *testing.T) {
	v := NewViewer()
	v.SetSize(80, 20)

	v.SetContent("test.md", "Test", "See [[other-note]] for details")
	rendered := v.Render()

	// The rendered output should contain the link text (may have ANSI styles)
	if !strings.Contains(rendered, "other-note") {
		t.Error("expected wiki-link text in rendered output")
	}
}

func TestViewerHighlightsTags(t *testing.T) {
	v := NewViewer()
	v.SetSize(80, 20)

	v.SetContent("test.md", "Test", "This has a #project tag")
	rendered := v.Render()

	if !strings.Contains(rendered, "project") {
		t.Error("expected tag text in rendered output")
	}
}

func TestViewerSetContentResetsScroll(t *testing.T) {
	v := NewViewer()
	v.SetSize(40, 5)

	lines := make([]string, 20)
	for i := range lines {
		lines[i] = "line " + formatCount(i)
	}
	v.SetContent("first.md", "First", strings.Join(lines, "\n"))
	v.PageDown()

	// Setting new content should reset scroll
	v.SetContent("second.md", "Second", "new content")
	rendered := v.Render()
	if !strings.Contains(rendered, "new content") {
		t.Error("expected new content visible after SetContent resets scroll")
	}
}
