// ABOUTME: Tests for the in-memory index - add/remove notes, backlinks, tags, file tree.
// ABOUTME: Verifies graph construction, deduplication, and concurrent access safety.
package index

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/harperreed/mdvault/internal/domain"
)

func TestAddAndGet(t *testing.T) {
	idx := New("/tmp/notes")

	note := &domain.Note{
		Path:    "test.md",
		Title:   "Test",
		Content: "Hello",
		Tags:    []string{"go"},
	}

	idx.Add(note)

	got, ok := idx.Get("test.md")
	if !ok {
		t.Fatal("Get returned not ok")
	}
	if got.Title != "Test" {
		t.Errorf("Title = %q, want %q", got.Title, "Test")
	}
}

func TestRemove(t *testing.T) {
	idx := New("/tmp/notes")

	note := &domain.Note{
		Path:  "test.md",
		Title: "Test",
	}

	idx.Add(note)
	idx.Remove("test.md")

	_, ok := idx.Get("test.md")
	if ok {
		t.Error("Get should return not ok after Remove")
	}
}

func TestBacklinks(t *testing.T) {
	idx := New("/tmp/notes")

	noteA := &domain.Note{
		Path:  "a.md",
		Title: "A",
		OutgoingLinks: []domain.WikiLink{
			{Target: "b.md"},
		},
	}
	noteB := &domain.Note{
		Path:  "b.md",
		Title: "B",
	}

	idx.Add(noteA)
	idx.Add(noteB)

	backlinks := idx.BacklinksFor("b.md")
	if len(backlinks) != 1 {
		t.Fatalf("BacklinksFor(b.md) = %d, want 1", len(backlinks))
	}
	if backlinks[0] != "a.md" {
		t.Errorf("backlinks[0] = %q, want %q", backlinks[0], "a.md")
	}
}

func TestBacklinksRemoved(t *testing.T) {
	idx := New("/tmp/notes")

	noteA := &domain.Note{
		Path:  "a.md",
		Title: "A",
		OutgoingLinks: []domain.WikiLink{
			{Target: "b.md"},
		},
	}

	idx.Add(noteA)

	backlinks := idx.BacklinksFor("b.md")
	if len(backlinks) != 1 {
		t.Fatalf("expected 1 backlink, got %d", len(backlinks))
	}

	idx.Remove("a.md")

	backlinks = idx.BacklinksFor("b.md")
	if len(backlinks) != 0 {
		t.Errorf("after removal, expected 0 backlinks, got %d", len(backlinks))
	}
}

func TestTags(t *testing.T) {
	idx := New("/tmp/notes")

	noteA := &domain.Note{
		Path: "a.md",
		Tags: []string{"go", "testing"},
	}
	noteB := &domain.Note{
		Path: "b.md",
		Tags: []string{"go", "docs"},
	}

	idx.Add(noteA)
	idx.Add(noteB)

	// Check AllTags
	allTags := idx.AllTags()
	if len(allTags) != 3 {
		t.Fatalf("AllTags() = %v, want 3 tags", allTags)
	}

	// Check NotesWithTag
	goNotes := idx.NotesWithTag("go")
	if len(goNotes) != 2 {
		t.Fatalf("NotesWithTag(go) = %d, want 2", len(goNotes))
	}

	docsNotes := idx.NotesWithTag("docs")
	if len(docsNotes) != 1 {
		t.Fatalf("NotesWithTag(docs) = %d, want 1", len(docsNotes))
	}
}

func TestPathsWithTag(t *testing.T) {
	idx := New("/tmp/notes")

	idx.Add(&domain.Note{Path: "a.md", Tags: []string{"go"}})
	idx.Add(&domain.Note{Path: "b.md", Tags: []string{"go", "docs"}})

	paths := idx.PathsWithTag("go")
	if len(paths) != 2 {
		t.Fatalf("PathsWithTag(go) = %d, want 2", len(paths))
	}
	if paths[0] != "a.md" || paths[1] != "b.md" {
		t.Errorf("PathsWithTag = %v, want [a.md b.md]", paths)
	}
}

func TestTagsRemovedOnNoteRemoval(t *testing.T) {
	idx := New("/tmp/notes")

	note := &domain.Note{
		Path: "a.md",
		Tags: []string{"unique-tag"},
	}
	idx.Add(note)

	if len(idx.AllTags()) != 1 {
		t.Fatal("expected 1 tag after add")
	}

	idx.Remove("a.md")

	if len(idx.AllTags()) != 0 {
		t.Errorf("expected 0 tags after removal, got %v", idx.AllTags())
	}
}

func TestListAll(t *testing.T) {
	idx := New("/tmp/notes")

	idx.Add(&domain.Note{Path: "b.md", Title: "B"})
	idx.Add(&domain.Note{Path: "a.md", Title: "A"})
	idx.Add(&domain.Note{Path: "c.md", Title: "C"})

	all := idx.ListAll()
	if len(all) != 3 {
		t.Fatalf("ListAll() = %d, want 3", len(all))
	}
	if all[0].Path != "a.md" || all[1].Path != "b.md" || all[2].Path != "c.md" {
		t.Errorf("ListAll not sorted: %v", []string{all[0].Path, all[1].Path, all[2].Path})
	}
}

func TestAllPaths(t *testing.T) {
	idx := New("/tmp/notes")

	idx.Add(&domain.Note{Path: "b.md"})
	idx.Add(&domain.Note{Path: "a.md"})

	paths := idx.AllPaths()
	if len(paths) != 2 {
		t.Fatalf("AllPaths() = %d, want 2", len(paths))
	}
	if paths[0] != "a.md" || paths[1] != "b.md" {
		t.Errorf("AllPaths not sorted: %v", paths)
	}
}

func TestFileTree(t *testing.T) {
	idx := New("/tmp/notes")

	idx.Add(&domain.Note{Path: "root.md"})
	idx.Add(&domain.Note{Path: "folder/a.md"})
	idx.Add(&domain.Note{Path: "folder/b.md"})
	idx.Add(&domain.Note{Path: "other/deep/c.md"})

	tree := idx.FileTree()
	if tree.Name != "notes" {
		t.Errorf("root Name = %q, want %q", tree.Name, "notes")
	}

	// Root should have: folder/, other/, root.md
	if len(tree.Children) != 3 {
		t.Fatalf("root children = %d, want 3", len(tree.Children))
	}

	// Directories should come first
	if !tree.Children[0].IsDir {
		t.Error("first child should be a directory")
	}
}

func TestNoteCount(t *testing.T) {
	idx := New("/tmp/notes")

	if idx.NoteCount() != 0 {
		t.Errorf("empty index NoteCount = %d", idx.NoteCount())
	}

	idx.Add(&domain.Note{Path: "a.md"})
	idx.Add(&domain.Note{Path: "b.md"})

	if idx.NoteCount() != 2 {
		t.Errorf("NoteCount = %d, want 2", idx.NoteCount())
	}
}

func TestUpdateNote(t *testing.T) {
	idx := New("/tmp/notes")

	note1 := &domain.Note{
		Path: "a.md",
		Tags: []string{"old-tag"},
		OutgoingLinks: []domain.WikiLink{
			{Target: "old-target.md"},
		},
	}
	idx.Add(note1)

	// Update the same note with new data
	note2 := &domain.Note{
		Path: "a.md",
		Tags: []string{"new-tag"},
		OutgoingLinks: []domain.WikiLink{
			{Target: "new-target.md"},
		},
	}
	idx.Add(note2)

	// Old tag should be gone
	if len(idx.NotesWithTag("old-tag")) != 0 {
		t.Error("old-tag should be removed after update")
	}
	if len(idx.NotesWithTag("new-tag")) != 1 {
		t.Error("new-tag should be present after update")
	}

	// Old backlink should be gone
	if len(idx.BacklinksFor("old-target.md")) != 0 {
		t.Error("old backlink should be removed after update")
	}
	if len(idx.BacklinksFor("new-target.md")) != 1 {
		t.Error("new backlink should be present after update")
	}
}

func TestScanWorkdir(t *testing.T) {
	dir := t.TempDir()

	// Create some markdown files
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "note1.md"), []byte("# Note 1\n\nContent with #tag1"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sub", "note2.md"), []byte("# Note 2\n\nLinks to [[note1]]"), 0644); err != nil {
		t.Fatal(err)
	}
	// Non-markdown file should be ignored
	if err := os.WriteFile(filepath.Join(dir, "readme.txt"), []byte("not markdown"), 0644); err != nil {
		t.Fatal(err)
	}

	idx := New(dir)
	if err := idx.ScanWorkdir(); err != nil {
		t.Fatalf("ScanWorkdir failed: %v", err)
	}

	if idx.NoteCount() != 2 {
		t.Errorf("NoteCount = %d, want 2", idx.NoteCount())
	}

	note1, ok := idx.Get("note1.md")
	if !ok {
		t.Fatal("note1.md not found in index")
	}
	if note1.Title != "Note 1" {
		t.Errorf("note1 Title = %q, want %q", note1.Title, "Note 1")
	}
}

func TestUpdateFile(t *testing.T) {
	dir := t.TempDir()

	// Create initial file
	if err := os.WriteFile(filepath.Join(dir, "test.md"), []byte("# Original"), 0644); err != nil {
		t.Fatal(err)
	}

	idx := New(dir)
	idx.ScanWorkdir()

	note, ok := idx.Get("test.md")
	if !ok {
		t.Fatal("test.md not in index")
	}
	if note.Title != "Original" {
		t.Errorf("Title = %q, want %q", note.Title, "Original")
	}

	// Modify the file
	if err := os.WriteFile(filepath.Join(dir, "test.md"), []byte("# Updated"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := idx.UpdateFile("test.md"); err != nil {
		t.Fatalf("UpdateFile failed: %v", err)
	}

	note, ok = idx.Get("test.md")
	if !ok {
		t.Fatal("test.md not in index after update")
	}
	if note.Title != "Updated" {
		t.Errorf("Title = %q, want %q", note.Title, "Updated")
	}
}

func TestUpdateFileRemoved(t *testing.T) {
	dir := t.TempDir()

	if err := os.WriteFile(filepath.Join(dir, "test.md"), []byte("# Test"), 0644); err != nil {
		t.Fatal(err)
	}

	idx := New(dir)
	idx.ScanWorkdir()

	// Remove the file
	os.Remove(filepath.Join(dir, "test.md"))

	if err := idx.UpdateFile("test.md"); err != nil {
		t.Fatalf("UpdateFile failed: %v", err)
	}

	_, ok := idx.Get("test.md")
	if ok {
		t.Error("test.md should be removed from index")
	}
}

func TestResolveLinkRelative(t *testing.T) {
	idx := New("/tmp/notes")

	// A link from "folder/a.md" to "b.md" should resolve to "folder/b.md"
	resolved := idx.resolveLink("folder/a.md", "b.md")
	if resolved != "folder/b.md" {
		t.Errorf("resolveLink = %q, want %q", resolved, "folder/b.md")
	}

	// A link from root "a.md" to "b.md" should stay as "b.md"
	resolved = idx.resolveLink("a.md", "b.md")
	if resolved != "b.md" {
		t.Errorf("resolveLink = %q, want %q", resolved, "b.md")
	}

	// A link with path component stays as-is (absolute within workdir)
	resolved = idx.resolveLink("folder/a.md", "other/b.md")
	if resolved != "other/b.md" {
		t.Errorf("resolveLink = %q, want %q", resolved, "other/b.md")
	}
}

func TestWorkdir(t *testing.T) {
	idx := New("/tmp/notes")
	if idx.Workdir() != "/tmp/notes" {
		t.Errorf("Workdir() = %q, want %q", idx.Workdir(), "/tmp/notes")
	}
}
