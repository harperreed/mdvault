// ABOUTME: Tests for the note viewer TUI component.
// ABOUTME: Verifies content display, highlighting, and scroll behavior.
package viewer

import (
	"strings"
	"testing"
)

func TestHighlightWikiLinks(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string // Just check it contains the link text
	}{
		{
			name:  "simple link",
			input: "See [[other-note]] here",
			want:  "other-note",
		},
		{
			name:  "no links",
			input: "Plain text",
			want:  "Plain text",
		},
		{
			name:  "link with display",
			input: "See [[target|Display]] here",
			want:  "target|Display",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := highlightWikiLinks(tt.input)
			if !strings.Contains(got, tt.want) {
				t.Errorf("highlightWikiLinks(%q) = %q, doesn't contain %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestHighlightTags(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "tag in text",
			input: "Has #golang here",
			want:  "#golang",
		},
		{
			name:  "no tags",
			input: "Plain text",
			want:  "Plain text",
		},
		{
			name:  "tag at start",
			input: "#start of line",
			want:  "#start",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := highlightTags(tt.input)
			if !strings.Contains(got, tt.want) {
				t.Errorf("highlightTags(%q) = %q, doesn't contain %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestSetContent(t *testing.T) {
	m := New()
	m.SetSize(80, 24)

	m.SetContent("test.md", "Test", "# Test\n\nContent")
	if m.Path() != "test.md" {
		t.Errorf("Path = %q, want %q", m.Path(), "test.md")
	}
	if m.Content() != "# Test\n\nContent" {
		t.Errorf("Content = %q, want expected", m.Content())
	}
}

func TestViewEmpty(t *testing.T) {
	m := New()
	m.SetSize(80, 24)

	view := m.View()
	if !strings.Contains(view, "Select a note") {
		t.Errorf("empty View = %q, should contain hint", view)
	}
}

func TestIsTagChar(t *testing.T) {
	tests := []struct {
		c    byte
		want bool
	}{
		{'a', true},
		{'Z', true},
		{'0', true},
		{'-', true},
		{'_', true},
		{' ', false},
		{'!', false},
		{'.', false},
	}

	for _, tt := range tests {
		if got := isTagChar(tt.c); got != tt.want {
			t.Errorf("isTagChar(%q) = %v, want %v", tt.c, got, tt.want)
		}
	}
}

func TestIsLetter(t *testing.T) {
	tests := []struct {
		c    byte
		want bool
	}{
		{'a', true},
		{'Z', true},
		{'0', false},
		{'-', false},
	}

	for _, tt := range tests {
		if got := isLetter(tt.c); got != tt.want {
			t.Errorf("isLetter(%q) = %v, want %v", tt.c, got, tt.want)
		}
	}
}
