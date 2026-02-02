// ABOUTME: Unit tests for the sync logic. Tests note creation, file writing,
// ABOUTME: and index updates during sync operations.
package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSyncerCreateNote(t *testing.T) {
	dir := t.TempDir()

	idx := NewIndex(dir)
	pk := NewPerkeepClient("http://localhost:1") // won't be used
	syncer := NewSyncer(idx, pk, dir)

	// Create a new note
	err := syncer.CreateNote("new/note.md", "# New Note\n\nContent here")
	if err != nil {
		t.Fatal(err)
	}

	// Verify file exists
	absPath := filepath.Join(dir, "new", "note.md")
	content, err := os.ReadFile(absPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "# New Note\n\nContent here" {
		t.Errorf("content = %q, want # New Note...", string(content))
	}

	// Verify index was updated
	note := idx.GetNote("new/note.md")
	if note == nil {
		t.Fatal("note not in index")
	}
	if note.Title != "New Note" {
		t.Errorf("title = %q, want New Note", note.Title)
	}
}

func TestSyncerHandleDelete(t *testing.T) {
	dir := t.TempDir()

	// Create initial note
	writeFile(t, dir, "todelete.md", "# Delete Me")

	idx := NewIndex(dir)
	idx.BuildFromDisk()

	pk := NewPerkeepClient("http://localhost:1")
	syncer := NewSyncer(idx, pk, dir)

	// Verify note is indexed
	if idx.GetNote("todelete.md") == nil {
		t.Fatal("note should be indexed")
	}

	// Handle delete
	syncer.HandleDelete("todelete.md")

	// Verify note is removed from index
	if idx.GetNote("todelete.md") != nil {
		t.Error("note should be removed from index")
	}
}

func TestSyncerCreateNoteWithTags(t *testing.T) {
	dir := t.TempDir()

	idx := NewIndex(dir)
	pk := NewPerkeepClient("http://localhost:1")
	syncer := NewSyncer(idx, pk, dir)

	content := "# Tagged Note\n\n#golang #testing\n\nSome content with [[link]]"
	err := syncer.CreateNote("tagged.md", content)
	if err != nil {
		t.Fatal(err)
	}

	note := idx.GetNote("tagged.md")
	if note == nil {
		t.Fatal("note not in index")
	}

	if len(note.Tags) != 2 {
		t.Errorf("got %d tags, want 2: %v", len(note.Tags), note.Tags)
	}

	if len(note.Links) != 1 {
		t.Errorf("got %d links, want 1: %v", len(note.Links), note.Links)
	}
}

func TestSyncerCreateNoteCreatesDirectories(t *testing.T) {
	dir := t.TempDir()

	idx := NewIndex(dir)
	pk := NewPerkeepClient("http://localhost:1")
	syncer := NewSyncer(idx, pk, dir)

	err := syncer.CreateNote("deep/nested/path/note.md", "# Deep")
	if err != nil {
		t.Fatal(err)
	}

	// Verify directory structure was created
	if _, err := os.Stat(filepath.Join(dir, "deep", "nested", "path")); err != nil {
		t.Errorf("directory structure not created: %v", err)
	}
}
