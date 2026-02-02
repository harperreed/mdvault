// ABOUTME: Unit tests for the markdown parser, covering wiki-link extraction, tag extraction,
// ABOUTME: and title extraction from markdown content.
package index

import (
	"testing"
)

func TestParseLinks(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    []string
	}{
		{
			name:    "single link",
			content: "Check out [[my-note]].",
			want:    []string{"my-note"},
		},
		{
			name:    "multiple links",
			content: "See [[note1]] and [[note2]].",
			want:    []string{"note1", "note2"},
		},
		{
			name:    "link with path",
			content: "See [[folder/nested]].",
			want:    []string{"folder/nested"},
		},
		{
			name:    "duplicate links deduplicated",
			content: "[[same]] and [[same]] again.",
			want:    []string{"same"},
		},
		{
			name:    "no links",
			content: "Just plain text.",
			want:    nil,
		},
		{
			name:    "link with spaces trimmed",
			content: "[[ spaced ]]",
			want:    []string{"spaced"},
		},
		{
			name:    "empty brackets ignored",
			content: "[[]]",
			want:    nil,
		},
		{
			name:    "links across multiple lines",
			content: "Line 1 [[a]]\nLine 2 [[b]]\nLine 3 [[c]]",
			want:    []string{"a", "b", "c"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseLinks(tt.content)
			if !stringSliceEqual(got, tt.want) {
				t.Errorf("ParseLinks() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseTags(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    []string
	}{
		{
			name:    "single tag",
			content: "This has a #greeting tag.",
			want:    []string{"greeting"},
		},
		{
			name:    "multiple tags",
			content: "Tags: #one #two #three",
			want:    []string{"one", "two", "three"},
		},
		{
			name:    "tag at start of word boundary",
			content: "#first word",
			want:    []string{"first"},
		},
		{
			name:    "heading not treated as tag",
			content: "# My Heading",
			want:    nil,
		},
		{
			name:    "multi-level heading not treated as tag",
			content: "## Sub Heading",
			want:    nil,
		},
		{
			name:    "tag with hyphens and underscores",
			content: "A #my-tag and #my_tag here.",
			want:    []string{"my-tag", "my_tag"},
		},
		{
			name:    "tags are lowercased",
			content: "A #MyTag here.",
			want:    []string{"mytag"},
		},
		{
			name:    "tag with numbers",
			content: "Version #v2 and #release3.",
			want:    []string{"v2", "release3"},
		},
		{
			name:    "no tags",
			content: "Just plain text with no tags.",
			want:    nil,
		},
		{
			name:    "tag must start with letter",
			content: "Not a tag: #123",
			want:    nil,
		},
		{
			name:    "duplicate tags deduplicated",
			content: "#same #same #same",
			want:    []string{"same"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseTags(tt.content)
			if !stringSliceEqual(got, tt.want) {
				t.Errorf("ParseTags() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseTitle(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{
			name:    "simple title",
			content: "# My Title\n\nContent here.",
			want:    "My Title",
		},
		{
			name:    "title not first line",
			content: "Some preamble\n\n# The Real Title\n\nContent.",
			want:    "The Real Title",
		},
		{
			name:    "no title",
			content: "No heading here, just text.",
			want:    "",
		},
		{
			name:    "h2 not used as title",
			content: "## Not a Title\n\nContent.",
			want:    "",
		},
		{
			name:    "first h1 wins",
			content: "# First\n\n# Second",
			want:    "First",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseTitle(tt.content)
			if got != tt.want {
				t.Errorf("ParseTitle() = %q, want %q", got, tt.want)
			}
		})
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
