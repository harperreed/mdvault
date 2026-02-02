// ABOUTME: Unit tests for the index package — wiki-link parsing, tag extraction,
// ABOUTME: backlink graph building, and file tree construction.
package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExtractWikiLinks(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    []string
	}{
		{
			name:    "single link",
			content: "See [[my-note]] for details",
			want:    []string{"my-note"},
		},
		{
			name:    "multiple links",
			content: "Link to [[note1]] and [[note2]]",
			want:    []string{"note1", "note2"},
		},
		{
			name:    "duplicate links",
			content: "[[foo]] and [[foo]] again",
			want:    []string{"foo"},
		},
		{
			name:    "link with spaces",
			content: "See [[my cool note]]",
			want:    []string{"my cool note"},
		},
		{
			name:    "link with path",
			content: "See [[folder/note]]",
			want:    []string{"folder/note"},
		},
		{
			name:    "no links",
			content: "Just plain text",
			want:    nil,
		},
		{
			name:    "link in heading",
			content: "# Title\n\nSee [[other]]",
			want:    []string{"other"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ExtractWikiLinks(tt.content)
			if len(got) != len(tt.want) {
				t.Fatalf("got %d links, want %d: %v vs %v", len(got), len(tt.want), got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("link[%d] = %q, want %q", i, got[i], tt.want[i])
				}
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
			content: "Some text #mytag here",
			want:    []string{"mytag"},
		},
		{
			name:    "multiple tags",
			content: "#foo and #bar",
			want:    []string{"foo", "bar"},
		},
		{
			name:    "tag at start of line",
			content: "#starttag rest of line",
			want:    []string{"starttag"},
		},
		{
			name:    "tag with path separator",
			content: "Tagged #project/subtag here",
			want:    []string{"project/subtag"},
		},
		{
			name:    "not a tag - number",
			content: "Issue #123 is fixed",
			want:    nil,
		},
		{
			name:    "not a tag - in code",
			content: "Use `#include` directive",
			// The backtick before # means it's not preceded by whitespace or start,
			// so our regex correctly skips it
			want: nil,
		},
		{
			name:    "heading is not a tag",
			content: "## Heading Two",
			// ## doesn't match because # must be preceded by space or start of string
			// and the next char after first # is another #
			want: nil,
		},
		{
			name:    "duplicate tags",
			content: "#dup and #dup again",
			want:    []string{"dup"},
		},
		{
			name:    "tag with underscore",
			content: "Hello #my_tag world",
			want:    []string{"my_tag"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ExtractTags(tt.content)
			if len(got) != len(tt.want) {
				t.Fatalf("got %d tags, want %d: %v vs %v", len(got), len(tt.want), got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("tag[%d] = %q, want %q", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestExtractTitle(t *testing.T) {
	tests := []struct {
		name    string
		relPath string
		content string
		want    string
	}{
		{
			name:    "h1 title",
			relPath: "notes.md",
			content: "# My Great Note\n\nContent here",
			want:    "My Great Note",
		},
		{
			name:    "no h1 uses filename",
			relPath: "my-note.md",
			content: "Just some content\n\nNo heading",
			want:    "my-note",
		},
		{
			name:    "h2 not used as title",
			relPath: "test.md",
			content: "## Second Level\n\nContent",
			want:    "test",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			note := parseNote(tt.relPath, tt.content)
			if note.Title != tt.want {
				t.Errorf("title = %q, want %q", note.Title, tt.want)
			}
		})
	}
}

func TestIndexBacklinks(t *testing.T) {
	dir := t.TempDir()

	// Create test files
	writeFile(t, dir, "note1.md", "# Note 1\n\nLinks to [[note2]]")
	writeFile(t, dir, "note2.md", "# Note 2\n\nLinks to [[note1]] and [[note3]]")
	writeFile(t, dir, "note3.md", "# Note 3\n\nNo links here")

	idx := NewIndex(dir)
	if err := idx.BuildFromDisk(); err != nil {
		t.Fatal(err)
	}

	// note1 links to note2, so note2's backlinks should include note1
	backlinks := idx.GetBacklinks("note2.md")
	if len(backlinks) != 1 || backlinks[0] != "note1.md" {
		t.Errorf("note2 backlinks = %v, want [note1.md]", backlinks)
	}

	// note2 links to note1, so note1's backlinks should include note2
	backlinks = idx.GetBacklinks("note1.md")
	if len(backlinks) != 1 || backlinks[0] != "note2.md" {
		t.Errorf("note1 backlinks = %v, want [note2.md]", backlinks)
	}

	// note2 links to note3, so note3's backlinks should include note2
	backlinks = idx.GetBacklinks("note3.md")
	if len(backlinks) != 1 || backlinks[0] != "note2.md" {
		t.Errorf("note3 backlinks = %v, want [note2.md]", backlinks)
	}
}

func TestIndexTags(t *testing.T) {
	dir := t.TempDir()

	writeFile(t, dir, "note1.md", "# Note 1\n\n#golang #coding")
	writeFile(t, dir, "note2.md", "# Note 2\n\n#golang #testing")
	writeFile(t, dir, "note3.md", "# Note 3\n\nNo tags")

	idx := NewIndex(dir)
	if err := idx.BuildFromDisk(); err != nil {
		t.Fatal(err)
	}

	tags := idx.AllTags()
	expectedTags := []string{"coding", "golang", "testing"}
	if len(tags) != len(expectedTags) {
		t.Fatalf("got %d tags, want %d: %v", len(tags), len(expectedTags), tags)
	}
	for i, tag := range tags {
		if tag != expectedTags[i] {
			t.Errorf("tag[%d] = %q, want %q", i, tag, expectedTags[i])
		}
	}

	golangNotes := idx.NotesWithTag("golang")
	if len(golangNotes) != 2 {
		t.Errorf("got %d notes with #golang, want 2", len(golangNotes))
	}
}

func TestIndexUpdateNote(t *testing.T) {
	dir := t.TempDir()

	writeFile(t, dir, "note1.md", "# Original\n\n[[note2]]")
	writeFile(t, dir, "note2.md", "# Note 2")

	idx := NewIndex(dir)
	if err := idx.BuildFromDisk(); err != nil {
		t.Fatal(err)
	}

	// Verify initial state
	if bl := idx.GetBacklinks("note2.md"); len(bl) != 1 {
		t.Fatalf("initial backlinks = %v, want 1", bl)
	}

	// Update note1 to remove the link
	writeFile(t, dir, "note1.md", "# Updated\n\nNo links now")
	if err := idx.UpdateNote("note1.md"); err != nil {
		t.Fatal(err)
	}

	// Backlinks should be gone
	if bl := idx.GetBacklinks("note2.md"); len(bl) != 0 {
		t.Errorf("after update backlinks = %v, want empty", bl)
	}
}

func TestIndexFileTree(t *testing.T) {
	dir := t.TempDir()

	os.MkdirAll(filepath.Join(dir, "folder"), 0o755)
	writeFile(t, dir, "root.md", "# Root")
	writeFile(t, dir, "folder/nested.md", "# Nested")

	idx := NewIndex(dir)
	if err := idx.BuildFromDisk(); err != nil {
		t.Fatal(err)
	}

	tree := idx.FileTree()
	if len(tree) != 2 {
		t.Fatalf("got %d root nodes, want 2", len(tree))
	}

	// Should have folder and root.md
	var foundDir, foundFile bool
	for _, node := range tree {
		if node.IsDir && node.Name == "folder" {
			foundDir = true
			if len(node.Children) != 1 {
				t.Errorf("folder has %d children, want 1", len(node.Children))
			}
		}
		if !node.IsDir && node.Name == "root.md" {
			foundFile = true
		}
	}
	if !foundDir {
		t.Error("missing folder node")
	}
	if !foundFile {
		t.Error("missing root.md node")
	}
}

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, name)
	os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
