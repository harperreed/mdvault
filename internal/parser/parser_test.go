// ABOUTME: Tests for the markdown parser - wiki-links, tags, and title extraction.
// ABOUTME: Covers edge cases like duplicate tags, display text in links, missing titles.
package parser

import (
	"testing"

	"github.com/harperreed/mdvault/internal/domain"
)

func TestExtractTitle(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{
			name:    "simple h1",
			content: "# Hello World",
			want:    "Hello World",
		},
		{
			name:    "h1 with content before",
			content: "some intro\n\n# The Title\n\nBody text",
			want:    "The Title",
		},
		{
			name:    "no h1",
			content: "## Not H1\n\nSome content",
			want:    "",
		},
		{
			name:    "h1 with extra spaces",
			content: "#   Spaced Title  ",
			want:    "Spaced Title",
		},
		{
			name:    "multiple h1s takes first",
			content: "# First\n\n# Second",
			want:    "First",
		},
		{
			name:    "empty content",
			content: "",
			want:    "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractTitle(tt.content)
			if got != tt.want {
				t.Errorf("extractTitle() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestExtractTags(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    []string
	}{
		{
			name:    "single tag",
			content: "Some text #golang here",
			want:    []string{"golang"},
		},
		{
			name:    "multiple tags",
			content: "Note with #tag1 and #tag2 stuff",
			want:    []string{"tag1", "tag2"},
		},
		{
			name:    "tag at start of line",
			content: "#toplevel tag",
			want:    []string{"toplevel"},
		},
		{
			name:    "duplicate tags deduplicated",
			content: "Has #dup and again #dup here",
			want:    []string{"dup"},
		},
		{
			name:    "tag with hyphens and underscores",
			content: "A #my-tag and #my_tag here",
			want:    []string{"my-tag", "my_tag"},
		},
		{
			name:    "no tags",
			content: "Just plain text",
			want:    nil,
		},
		{
			name:    "numbers not at start",
			content: "A #tag123 here",
			want:    []string{"tag123"},
		},
		{
			name:    "pure number not a tag",
			content: "Issue #123 here",
			want:    nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractTags(tt.content)
			if !stringSliceEqual(got, tt.want) {
				t.Errorf("extractTags() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestExtractLinks(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantLen int
		check   func(t *testing.T, links []domain.WikiLink)
	}{
		{
			name:    "single link",
			content: "See [[other-note]] for more",
			wantLen: 1,
			check: func(t *testing.T, links []domain.WikiLink) {
				if links[0].Target != "other-note.md" {
					t.Errorf("Target = %q, want %q", links[0].Target, "other-note.md")
				}
				if links[0].Display != "" {
					t.Errorf("Display = %q, want empty", links[0].Display)
				}
			},
		},
		{
			name:    "link with display text",
			content: "See [[target|displayed text]] here",
			wantLen: 1,
			check: func(t *testing.T, links []domain.WikiLink) {
				if links[0].Target != "target.md" {
					t.Errorf("Target = %q, want %q", links[0].Target, "target.md")
				}
				if links[0].Display != "displayed text" {
					t.Errorf("Display = %q, want %q", links[0].Display, "displayed text")
				}
			},
		},
		{
			name:    "link with .md extension",
			content: "See [[already.md]] here",
			wantLen: 1,
			check: func(t *testing.T, links []domain.WikiLink) {
				if links[0].Target != "already.md" {
					t.Errorf("Target = %q, want %q", links[0].Target, "already.md")
				}
			},
		},
		{
			name:    "multiple links on same line",
			content: "Links [[one]] and [[two]] here",
			wantLen: 2,
			check: func(t *testing.T, links []domain.WikiLink) {
				if links[0].Target != "one.md" {
					t.Errorf("links[0].Target = %q, want %q", links[0].Target, "one.md")
				}
				if links[1].Target != "two.md" {
					t.Errorf("links[1].Target = %q, want %q", links[1].Target, "two.md")
				}
			},
		},
		{
			name:    "link with path",
			content: "See [[folder/note]] for details",
			wantLen: 1,
			check: func(t *testing.T, links []domain.WikiLink) {
				if links[0].Target != "folder/note.md" {
					t.Errorf("Target = %q, want %q", links[0].Target, "folder/note.md")
				}
			},
		},
		{
			name:    "link line numbers",
			content: "Line 1\n[[link-on-2]]\nLine 3\n[[link-on-4]]",
			wantLen: 2,
			check: func(t *testing.T, links []domain.WikiLink) {
				if links[0].Line != 2 {
					t.Errorf("links[0].Line = %d, want 2", links[0].Line)
				}
				if links[1].Line != 4 {
					t.Errorf("links[1].Line = %d, want 4", links[1].Line)
				}
			},
		},
		{
			name:    "no links",
			content: "Plain text without any links",
			wantLen: 0,
			check:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractLinks(tt.content)
			if len(got) != tt.wantLen {
				t.Errorf("extractLinks() returned %d links, want %d", len(got), tt.wantLen)
				return
			}
			if tt.check != nil {
				tt.check(t, got)
			}
		})
	}
}

func TestParse(t *testing.T) {
	content := `# My Note

This is a note with #golang and #testing tags.

It links to [[other-note]] and [[folder/deep|Deep Note]].
`

	result := Parse(content)

	if result.Title != "My Note" {
		t.Errorf("Title = %q, want %q", result.Title, "My Note")
	}

	if len(result.Tags) != 2 {
		t.Fatalf("Tags count = %d, want 2", len(result.Tags))
	}
	if result.Tags[0] != "golang" || result.Tags[1] != "testing" {
		t.Errorf("Tags = %v, want [golang, testing]", result.Tags)
	}

	if len(result.Links) != 2 {
		t.Fatalf("Links count = %d, want 2", len(result.Links))
	}
	if result.Links[0].Target != "other-note.md" {
		t.Errorf("Links[0].Target = %q, want %q", result.Links[0].Target, "other-note.md")
	}
	if result.Links[1].Target != "folder/deep.md" {
		t.Errorf("Links[1].Target = %q, want %q", result.Links[1].Target, "folder/deep.md")
	}
	if result.Links[1].Display != "Deep Note" {
		t.Errorf("Links[1].Display = %q, want %q", result.Links[1].Display, "Deep Note")
	}
}

func TestNoteFromFile(t *testing.T) {
	content := `# Test Note

Content with #tag1.
`
	note := NoteFromFile("folder/test.md", content)

	if note.Path != "folder/test.md" {
		t.Errorf("Path = %q, want %q", note.Path, "folder/test.md")
	}
	if note.Title != "Test Note" {
		t.Errorf("Title = %q, want %q", note.Title, "Test Note")
	}
	if len(note.Tags) != 1 || note.Tags[0] != "tag1" {
		t.Errorf("Tags = %v, want [tag1]", note.Tags)
	}
}

func TestNoteFromFileFallbackTitle(t *testing.T) {
	content := "No heading here, just text."
	note := NoteFromFile("my-note.md", content)

	if note.Title != "my-note" {
		t.Errorf("Title = %q, want %q", note.Title, "my-note")
	}
}

func stringSliceEqual(a, b []string) bool {
	if len(a) == 0 && len(b) == 0 {
		return true
	}
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
