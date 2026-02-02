// ABOUTME: Tests for the sync engine - local-to-remote, remote-to-local, conflict resolution.
// ABOUTME: Uses MockStorage and temp directories to verify sync behavior.
package sync

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/harperreed/mdvault/internal/domain"
	"github.com/harperreed/mdvault/internal/index"
	"github.com/harperreed/mdvault/internal/perkeep"
)

func TestHandleCreateEvent(t *testing.T) {
	dir := t.TempDir()
	store := perkeep.NewMockStorage()
	idx := index.New(dir)

	engine := New(dir, store, idx)

	// Create a file in the workdir
	content := "# Test\n\nContent with #tag1"
	if err := os.WriteFile(filepath.Join(dir, "test.md"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	err := engine.HandleEvent(ctx, domain.WatchEvent{
		Path: "test.md",
		Op:   domain.OpCreate,
	})
	if err != nil {
		t.Fatalf("HandleEvent failed: %v", err)
	}

	// Verify note is in index
	note, ok := idx.Get("test.md")
	if !ok {
		t.Fatal("note not found in index after create")
	}
	if note.Title != "Test" {
		t.Errorf("Title = %q, want %q", note.Title, "Test")
	}

	// Verify note is in storage
	if store.NoteCount() != 1 {
		t.Errorf("storage NoteCount = %d, want 1", store.NoteCount())
	}

	// Verify pathToRef mapping
	_, ok = engine.PathToRef("test.md")
	if !ok {
		t.Error("PathToRef should return true after create")
	}
}

func TestHandleModifyEvent(t *testing.T) {
	dir := t.TempDir()
	store := perkeep.NewMockStorage()
	idx := index.New(dir)

	engine := New(dir, store, idx)
	ctx := context.Background()

	// Create initial file
	if err := os.WriteFile(filepath.Join(dir, "mod.md"), []byte("# Original"), 0644); err != nil {
		t.Fatal(err)
	}

	engine.HandleEvent(ctx, domain.WatchEvent{Path: "mod.md", Op: domain.OpCreate})

	// Modify file
	if err := os.WriteFile(filepath.Join(dir, "mod.md"), []byte("# Updated"), 0644); err != nil {
		t.Fatal(err)
	}

	err := engine.HandleEvent(ctx, domain.WatchEvent{Path: "mod.md", Op: domain.OpModify})
	if err != nil {
		t.Fatalf("HandleEvent modify failed: %v", err)
	}

	// Verify index was updated
	note, ok := idx.Get("mod.md")
	if !ok {
		t.Fatal("note not found in index after modify")
	}
	if note.Title != "Updated" {
		t.Errorf("Title = %q, want %q", note.Title, "Updated")
	}
}

func TestHandleDeleteEvent(t *testing.T) {
	dir := t.TempDir()
	store := perkeep.NewMockStorage()
	idx := index.New(dir)

	engine := New(dir, store, idx)
	ctx := context.Background()

	// Create then delete
	if err := os.WriteFile(filepath.Join(dir, "del.md"), []byte("# Delete Me"), 0644); err != nil {
		t.Fatal(err)
	}
	engine.HandleEvent(ctx, domain.WatchEvent{Path: "del.md", Op: domain.OpCreate})

	// Remove file
	os.Remove(filepath.Join(dir, "del.md"))
	err := engine.HandleEvent(ctx, domain.WatchEvent{Path: "del.md", Op: domain.OpDelete})
	if err != nil {
		t.Fatalf("HandleEvent delete failed: %v", err)
	}

	// Verify removed from index
	_, ok := idx.Get("del.md")
	if ok {
		t.Error("note should not be in index after delete")
	}

	// Verify removed from storage
	if store.NoteCount() != 0 {
		t.Errorf("storage NoteCount = %d, want 0", store.NoteCount())
	}
}

func TestPullRemoteNewFile(t *testing.T) {
	dir := t.TempDir()
	store := perkeep.NewMockStorage()
	idx := index.New(dir)

	engine := New(dir, store, idx)
	ctx := context.Background()

	// Put a note directly in storage (simulating remote)
	store.PutNote(ctx, &domain.Note{
		Path:    "remote.md",
		Title:   "Remote Note",
		Content: "# Remote Note\n\nFrom Perkeep",
		ModTime: time.Now(),
	})

	// Pull should create the local file
	if err := engine.PullRemote(ctx); err != nil {
		t.Fatalf("PullRemote failed: %v", err)
	}

	// Verify local file was created
	content, err := os.ReadFile(filepath.Join(dir, "remote.md"))
	if err != nil {
		t.Fatalf("local file not created: %v", err)
	}
	if string(content) != "# Remote Note\n\nFrom Perkeep" {
		t.Errorf("content = %q, want remote content", string(content))
	}

	// Verify index was updated
	note, ok := idx.Get("remote.md")
	if !ok {
		t.Fatal("note not in index after pull")
	}
	if note.Title != "Remote Note" {
		t.Errorf("Title = %q, want %q", note.Title, "Remote Note")
	}
}

func TestPullRemoteConflict(t *testing.T) {
	dir := t.TempDir()
	store := perkeep.NewMockStorage()
	idx := index.New(dir)

	engine := New(dir, store, idx)
	ctx := context.Background()

	// Create local file with old timestamp
	localPath := filepath.Join(dir, "conflict.md")
	if err := os.WriteFile(localPath, []byte("local content"), 0644); err != nil {
		t.Fatal(err)
	}
	// Set old modification time
	oldTime := time.Now().Add(-1 * time.Hour)
	os.Chtimes(localPath, oldTime, oldTime)

	// Put newer remote version
	store.PutNote(ctx, &domain.Note{
		Path:    "conflict.md",
		Title:   "Conflict",
		Content: "remote content",
		ModTime: time.Now(),
	})

	// Pull should detect conflict and save local version
	if err := engine.PullRemote(ctx); err != nil {
		t.Fatalf("PullRemote failed: %v", err)
	}

	// Verify remote content won (last-write-wins)
	content, err := os.ReadFile(localPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "remote content" {
		t.Errorf("content = %q, want %q", string(content), "remote content")
	}

	// Verify conflict file was saved
	conflictDir := filepath.Join(dir, ".mdvault", "conflicts")
	entries, err := os.ReadDir(conflictDir)
	if err != nil {
		t.Fatalf("conflict dir not created: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 conflict file, got %d", len(entries))
	}

	// Read conflict file
	conflictContent, err := os.ReadFile(filepath.Join(conflictDir, entries[0].Name()))
	if err != nil {
		t.Fatal(err)
	}
	if string(conflictContent) != "local content" {
		t.Errorf("conflict file = %q, want %q", string(conflictContent), "local content")
	}
}

func TestPullRemoteNoConflictWhenSame(t *testing.T) {
	dir := t.TempDir()
	store := perkeep.NewMockStorage()
	idx := index.New(dir)

	engine := New(dir, store, idx)
	ctx := context.Background()

	// Create local file with same content as remote
	localPath := filepath.Join(dir, "same.md")
	if err := os.WriteFile(localPath, []byte("same content"), 0644); err != nil {
		t.Fatal(err)
	}
	oldTime := time.Now().Add(-1 * time.Hour)
	os.Chtimes(localPath, oldTime, oldTime)

	store.PutNote(ctx, &domain.Note{
		Path:    "same.md",
		Content: "same content",
		ModTime: time.Now(),
	})

	if err := engine.PullRemote(ctx); err != nil {
		t.Fatalf("PullRemote failed: %v", err)
	}

	// No conflict file should exist
	conflictDir := filepath.Join(dir, ".mdvault", "conflicts")
	_, err := os.ReadDir(conflictDir)
	if err == nil {
		t.Error("conflict dir should not exist when content is the same")
	}
}

func TestWriteLocalFileCreatesDir(t *testing.T) {
	dir := t.TempDir()
	store := perkeep.NewMockStorage()
	idx := index.New(dir)
	engine := New(dir, store, idx)

	absPath := filepath.Join(dir, "sub", "deep", "file.md")
	if err := engine.writeLocalFile(absPath, "content"); err != nil {
		t.Fatalf("writeLocalFile failed: %v", err)
	}

	content, err := os.ReadFile(absPath)
	if err != nil {
		t.Fatalf("file not created: %v", err)
	}
	if string(content) != "content" {
		t.Errorf("content = %q, want %q", string(content), "content")
	}
}

func TestHandleRenameEvent(t *testing.T) {
	dir := t.TempDir()
	store := perkeep.NewMockStorage()
	idx := index.New(dir)

	engine := New(dir, store, idx)
	ctx := context.Background()

	// Create a file first
	if err := os.WriteFile(filepath.Join(dir, "old.md"), []byte("# Old"), 0644); err != nil {
		t.Fatal(err)
	}
	engine.HandleEvent(ctx, domain.WatchEvent{Path: "old.md", Op: domain.OpCreate})

	// Rename event (treated as delete)
	err := engine.HandleEvent(ctx, domain.WatchEvent{Path: "old.md", Op: domain.OpRename})
	if err != nil {
		t.Fatalf("HandleEvent rename failed: %v", err)
	}

	// Old path should be gone from index
	_, ok := idx.Get("old.md")
	if ok {
		t.Error("old.md should not be in index after rename")
	}
}
