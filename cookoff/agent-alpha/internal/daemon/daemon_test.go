// ABOUTME: Tests for the daemon server and client communication over Unix socket.
// ABOUTME: Verifies request/response handling for all API methods.
package daemon

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/harper/mdfriend/internal/domain"
	"github.com/harper/mdfriend/internal/index"
	"github.com/harper/mdfriend/internal/perkeep"
	syncpkg "github.com/harper/mdfriend/internal/sync"
	"github.com/harper/mdfriend/internal/watcher"
)

func setupTestDaemon(t *testing.T) (*Server, *Client, func()) {
	t.Helper()

	dir := t.TempDir()
	socketPath := filepath.Join(dir, "test.sock")

	// Create a test note file
	if err := os.WriteFile(filepath.Join(dir, "test.md"), []byte("# Test\n\nContent #tag1"), 0644); err != nil {
		t.Fatal(err)
	}

	idx := index.New(dir)
	idx.ScanWorkdir()

	store := perkeep.NewMockStorage()
	syncEngine := syncpkg.New(dir, store, idx)

	w, err := watcher.New(dir, 50, nil)
	if err != nil {
		t.Fatal(err)
	}

	server := NewServer(socketPath, dir, idx, syncEngine, w)
	ctx := context.Background()

	if err := server.Start(ctx); err != nil {
		t.Fatal(err)
	}

	// Give the server a moment to start listening
	time.Sleep(100 * time.Millisecond)

	client := NewClient(socketPath)
	if err := client.Connect(); err != nil {
		server.Stop()
		t.Fatal(err)
	}

	cleanup := func() {
		client.Close()
		server.Stop()
	}

	return server, client, cleanup
}

func TestDaemonListNotes(t *testing.T) {
	_, client, cleanup := setupTestDaemon(t)
	defer cleanup()

	notes, err := client.ListNotes()
	if err != nil {
		t.Fatalf("ListNotes failed: %v", err)
	}

	if len(notes) != 1 {
		t.Fatalf("ListNotes returned %d, want 1", len(notes))
	}
	if notes[0].Path != "test.md" {
		t.Errorf("notes[0].Path = %q, want %q", notes[0].Path, "test.md")
	}
	if notes[0].Title != "Test" {
		t.Errorf("notes[0].Title = %q, want %q", notes[0].Title, "Test")
	}
}

func TestDaemonGetNote(t *testing.T) {
	_, client, cleanup := setupTestDaemon(t)
	defer cleanup()

	note, err := client.GetNote("test.md")
	if err != nil {
		t.Fatalf("GetNote failed: %v", err)
	}

	if note.Title != "Test" {
		t.Errorf("Title = %q, want %q", note.Title, "Test")
	}
	if note.Content != "# Test\n\nContent #tag1" {
		t.Errorf("Content = %q, want expected", note.Content)
	}
}

func TestDaemonGetNoteNotFound(t *testing.T) {
	_, client, cleanup := setupTestDaemon(t)
	defer cleanup()

	_, err := client.GetNote("nonexistent.md")
	if err == nil {
		t.Error("GetNote for nonexistent should fail")
	}
}

func TestDaemonGetTags(t *testing.T) {
	_, client, cleanup := setupTestDaemon(t)
	defer cleanup()

	tags, err := client.GetTags()
	if err != nil {
		t.Fatalf("GetTags failed: %v", err)
	}

	if len(tags) != 1 || tags[0] != "tag1" {
		t.Errorf("tags = %v, want [tag1]", tags)
	}
}

func TestDaemonGetBacklinks(t *testing.T) {
	_, client, cleanup := setupTestDaemon(t)
	defer cleanup()

	backlinks, err := client.GetBacklinks("test.md")
	if err != nil {
		t.Fatalf("GetBacklinks failed: %v", err)
	}

	// No backlinks expected for this note
	if len(backlinks) != 0 {
		t.Errorf("backlinks = %v, want empty", backlinks)
	}
}

func TestDaemonSaveNote(t *testing.T) {
	server, client, cleanup := setupTestDaemon(t)
	defer cleanup()

	err := client.SaveNote("test.md", "# Updated\n\nNew content #newtag")
	if err != nil {
		t.Fatalf("SaveNote failed: %v", err)
	}

	// Verify the file was updated
	content, err := os.ReadFile(filepath.Join(server.workdir, "test.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "# Updated\n\nNew content #newtag" {
		t.Errorf("file content = %q, want updated content", string(content))
	}

	// Verify index was updated
	note, ok := server.index.Get("test.md")
	if !ok {
		t.Fatal("note not in index after save")
	}
	if note.Title != "Updated" {
		t.Errorf("Title = %q, want %q", note.Title, "Updated")
	}
}

func TestDaemonCreateNote(t *testing.T) {
	server, client, cleanup := setupTestDaemon(t)
	defer cleanup()

	err := client.CreateNote("new-note.md")
	if err != nil {
		t.Fatalf("CreateNote failed: %v", err)
	}

	// Verify file was created
	content, err := os.ReadFile(filepath.Join(server.workdir, "new-note.md"))
	if err != nil {
		t.Fatalf("file not created: %v", err)
	}
	if len(content) == 0 {
		t.Error("file should have content")
	}

	// Verify in index
	note, ok := server.index.Get("new-note.md")
	if !ok {
		t.Fatal("new note not in index")
	}
	if note.Title != "new-note" {
		t.Errorf("Title = %q, want %q", note.Title, "new-note")
	}
}

func TestDaemonCreateNoteSubdir(t *testing.T) {
	server, client, cleanup := setupTestDaemon(t)
	defer cleanup()

	err := client.CreateNote("sub/deep/note.md")
	if err != nil {
		t.Fatalf("CreateNote failed: %v", err)
	}

	// Verify file was created in subdirectory
	_, err = os.Stat(filepath.Join(server.workdir, "sub", "deep", "note.md"))
	if err != nil {
		t.Fatalf("file not created in subdir: %v", err)
	}
}

func TestDaemonFileTree(t *testing.T) {
	_, client, cleanup := setupTestDaemon(t)
	defer cleanup()

	tree, err := client.GetFileTree()
	if err != nil {
		t.Fatalf("GetFileTree failed: %v", err)
	}

	if tree == nil {
		t.Fatal("tree is nil")
	}

	// Should have at least the test.md file
	found := false
	for _, child := range tree.Children {
		if child.Name == "test.md" {
			found = true
			break
		}
	}
	if !found {
		t.Error("test.md not found in file tree")
	}
}

// Suppress unused import warnings
var _ = domain.WatchEvent{}
