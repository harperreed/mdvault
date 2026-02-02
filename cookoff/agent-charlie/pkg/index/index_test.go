// ABOUTME: Unit tests for the in-memory index, covering build, backlink resolution,
// ABOUTME: tag queries, link resolution, and file update/removal operations.
package index

import (
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func setupTestDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	// Create test files
	writeFile(t, dir, "hello.md", "# Hello\n\nA note with #greeting tag.\nLinks to [[world]] and [[folder/deep]].\n")
	writeFile(t, dir, "world.md", "# World\n\nA note about the #world.\nLinks back to [[hello]].\n")

	os.MkdirAll(filepath.Join(dir, "folder"), 0755)
	writeFile(t, dir, "folder/deep.md", "# Deep Note\n\nA #nested #deep note.\nSee [[hello]].\n")

	return dir
}

func writeFile(t *testing.T, dir, relPath, content string) {
	t.Helper()
	absPath := filepath.Join(dir, relPath)
	if err := os.MkdirAll(filepath.Dir(absPath), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(absPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestIndexBuild(t *testing.T) {
	dir := setupTestDir(t)
	idx := New(dir)

	if err := idx.Build(); err != nil {
		t.Fatalf("Build() error: %v", err)
	}

	// Should find all 3 notes
	notes := idx.AllNotes()
	if len(notes) != 3 {
		t.Errorf("AllNotes() count = %d, want 3", len(notes))
	}

	// Check specific note
	hello := idx.GetNote("hello.md")
	if hello == nil {
		t.Fatal("GetNote(hello.md) returned nil")
	}
	if hello.Title != "Hello" {
		t.Errorf("hello.Title = %q, want %q", hello.Title, "Hello")
	}
	if len(hello.Links) != 2 {
		t.Errorf("hello.Links count = %d, want 2", len(hello.Links))
	}
	if len(hello.Tags) != 1 || hello.Tags[0] != "greeting" {
		t.Errorf("hello.Tags = %v, want [greeting]", hello.Tags)
	}
}

func TestIndexBacklinks(t *testing.T) {
	dir := setupTestDir(t)
	idx := New(dir)

	if err := idx.Build(); err != nil {
		t.Fatalf("Build() error: %v", err)
	}

	// hello.md is linked from world.md and folder/deep.md
	backlinks := idx.Backlinks("hello")
	sort.Strings(backlinks)
	if len(backlinks) != 2 {
		t.Fatalf("Backlinks(hello) count = %d, want 2; got %v", len(backlinks), backlinks)
	}
	if backlinks[0] != "folder/deep.md" || backlinks[1] != "world.md" {
		t.Errorf("Backlinks(hello) = %v, want [folder/deep.md world.md]", backlinks)
	}

	// world.md is linked from hello.md
	backlinks = idx.Backlinks("world")
	if len(backlinks) != 1 || backlinks[0] != "hello.md" {
		t.Errorf("Backlinks(world) = %v, want [hello.md]", backlinks)
	}
}

func TestIndexTags(t *testing.T) {
	dir := setupTestDir(t)
	idx := New(dir)

	if err := idx.Build(); err != nil {
		t.Fatalf("Build() error: %v", err)
	}

	// Check all tags
	allTags := idx.AllTags()
	sort.Strings(allTags)
	expected := []string{"deep", "greeting", "nested", "world"}
	if !stringSliceEqual(allTags, expected) {
		t.Errorf("AllTags() = %v, want %v", allTags, expected)
	}

	// Check notes with specific tag
	greetingNotes := idx.NotesWithTag("greeting")
	if len(greetingNotes) != 1 || greetingNotes[0] != "hello.md" {
		t.Errorf("NotesWithTag(greeting) = %v, want [hello.md]", greetingNotes)
	}
}

func TestIndexResolveLink(t *testing.T) {
	dir := setupTestDir(t)
	idx := New(dir)

	if err := idx.Build(); err != nil {
		t.Fatalf("Build() error: %v", err)
	}

	tests := []struct {
		target   string
		wantPath string
		wantOk   bool
	}{
		{"hello", "hello.md", true},
		{"hello.md", "hello.md", true},
		{"folder/deep", "folder/deep.md", true},
		{"deep", "folder/deep.md", true}, // filename match
		{"nonexistent", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.target, func(t *testing.T) {
			got, ok := idx.ResolveLink(tt.target)
			if ok != tt.wantOk {
				t.Errorf("ResolveLink(%q) ok = %v, want %v", tt.target, ok, tt.wantOk)
			}
			if got != tt.wantPath {
				t.Errorf("ResolveLink(%q) = %q, want %q", tt.target, got, tt.wantPath)
			}
		})
	}
}

func TestIndexUpdateFile(t *testing.T) {
	dir := setupTestDir(t)
	idx := New(dir)

	if err := idx.Build(); err != nil {
		t.Fatalf("Build() error: %v", err)
	}

	// Modify hello.md to add a new tag
	writeFile(t, dir, "hello.md", "# Hello Updated\n\nNew content with #updated tag.\n")

	if err := idx.UpdateFile("hello.md"); err != nil {
		t.Fatalf("UpdateFile() error: %v", err)
	}

	hello := idx.GetNote("hello.md")
	if hello.Title != "Hello Updated" {
		t.Errorf("After update, title = %q, want %q", hello.Title, "Hello Updated")
	}
	if len(hello.Tags) != 1 || hello.Tags[0] != "updated" {
		t.Errorf("After update, tags = %v, want [updated]", hello.Tags)
	}
}

func TestIndexRemoveFile(t *testing.T) {
	dir := setupTestDir(t)
	idx := New(dir)

	if err := idx.Build(); err != nil {
		t.Fatalf("Build() error: %v", err)
	}

	idx.RemoveFile("hello.md")

	if note := idx.GetNote("hello.md"); note != nil {
		t.Error("After RemoveFile, GetNote should return nil")
	}

	notes := idx.AllNotes()
	if len(notes) != 2 {
		t.Errorf("After RemoveFile, AllNotes count = %d, want 2", len(notes))
	}

	// Backlinks to hello should be gone
	backlinks := idx.Backlinks("hello")
	// The notes still reference hello, but hello is gone from the notes map
	// backlinks are rebuilt from remaining notes, so world.md and folder/deep.md
	// still have links pointing to hello
	if len(backlinks) != 2 {
		t.Errorf("After RemoveFile, backlinks to hello = %d, want 2 (other notes still link to it)", len(backlinks))
	}
}
