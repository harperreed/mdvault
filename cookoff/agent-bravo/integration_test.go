// ABOUTME: Integration tests that exercise the full workflow — index building,
// ABOUTME: watcher events, sync operations, and daemon socket communication.
package main

import (
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFullWorkflow(t *testing.T) {
	dir := t.TempDir()

	// Create a mini knowledge base
	os.MkdirAll(filepath.Join(dir, "projects"), 0o755)
	os.MkdirAll(filepath.Join(dir, "daily"), 0o755)

	writeFile(t, dir, "index.md", "# My Notes\n\nSee [[projects/golang]] and [[daily/today]]\n\n#index")
	writeFile(t, dir, "projects/golang.md", "# Golang\n\nLearning Go. See [[index]]\n\n#golang #coding")
	writeFile(t, dir, "projects/rust.md", "# Rust\n\nLearning Rust. See [[projects/golang]]\n\n#rust #coding")
	writeFile(t, dir, "daily/today.md", "# Today\n\nWorked on [[projects/golang]] and [[projects/rust]]\n\n#daily")

	// Build index
	idx := NewIndex(dir)
	if err := idx.BuildFromDisk(); err != nil {
		t.Fatal(err)
	}

	// Verify all notes indexed
	notes := idx.AllNotes()
	if len(notes) != 4 {
		t.Fatalf("got %d notes, want 4", len(notes))
	}

	// Verify tags
	tags := idx.AllTags()
	expectedTags := []string{"coding", "daily", "golang", "index", "rust"}
	if len(tags) != len(expectedTags) {
		t.Fatalf("got %d tags, want %d: %v", len(tags), len(expectedTags), tags)
	}
	for i, tag := range tags {
		if tag != expectedTags[i] {
			t.Errorf("tag[%d] = %q, want %q", i, tag, expectedTags[i])
		}
	}

	// Verify backlinks
	golangBacklinks := idx.GetBacklinks("projects/golang.md")
	if len(golangBacklinks) != 3 {
		t.Errorf("golang backlinks = %v, want 3 items (index, rust, today)", golangBacklinks)
	}

	// Verify wiki-link resolution
	resolved := idx.ResolveWikiLink("golang")
	if resolved != "projects/golang.md" {
		t.Errorf("resolved = %q, want projects/golang.md", resolved)
	}

	// Verify tag filter
	codingNotes := idx.NotesWithTag("coding")
	if len(codingNotes) != 2 {
		t.Errorf("coding notes = %d, want 2", len(codingNotes))
	}

	// Verify file tree
	tree := idx.FileTree()
	if len(tree) < 2 {
		t.Errorf("tree root nodes = %d, want at least 2 (daily, index.md, projects)", len(tree))
	}
}

func TestDaemonSocket(t *testing.T) {
	dir := t.TempDir()
	socketPath := filepath.Join(dir, "test.sock")

	writeFile(t, dir, "note1.md", "# Note 1\n\n#tag1 #tag2\n\nLinks to [[note2]]")
	writeFile(t, dir, "note2.md", "# Note 2\n\n#tag2")

	cfg := Config{
		Perkeep: PerkeepConfig{Server: "http://localhost:1"},
		Workdir: WorkdirConfig{Path: dir},
		Daemon:  DaemonConfig{Socket: socketPath, DebounceMs: 100},
	}

	daemon := NewDaemon(cfg)

	// Build index manually (don't run full daemon)
	daemon.idx.BuildFromDisk()

	// Start socket manually
	if err := daemon.startSocket(); err != nil {
		t.Fatal(err)
	}
	defer daemon.stopSocket()

	// Give socket time to start
	time.Sleep(50 * time.Millisecond)

	// Test "list" action
	resp := sendSocketRequest(t, socketPath, SocketRequest{Action: "list"})
	if !resp.OK {
		t.Errorf("list response not OK: %s", resp.Error)
	}
	if len(resp.Notes) != 2 {
		t.Errorf("got %d notes, want 2", len(resp.Notes))
	}

	// Test "tags" action
	resp = sendSocketRequest(t, socketPath, SocketRequest{Action: "tags"})
	if !resp.OK {
		t.Errorf("tags response not OK: %s", resp.Error)
	}
	if len(resp.Tags) != 2 {
		t.Errorf("got %d tags, want 2: %v", len(resp.Tags), resp.Tags)
	}

	// Test "backlinks" action
	resp = sendSocketRequest(t, socketPath, SocketRequest{Action: "backlinks", Path: "note2.md"})
	if !resp.OK {
		t.Errorf("backlinks response not OK: %s", resp.Error)
	}
	if len(resp.Backlinks) != 1 {
		t.Errorf("got %d backlinks, want 1: %v", len(resp.Backlinks), resp.Backlinks)
	}

	// Test "notes_by_tag" action
	resp = sendSocketRequest(t, socketPath, SocketRequest{Action: "notes_by_tag", Tag: "tag2"})
	if !resp.OK {
		t.Errorf("notes_by_tag response not OK: %s", resp.Error)
	}
	if len(resp.Notes) != 2 {
		t.Errorf("got %d notes with tag2, want 2", len(resp.Notes))
	}

	// Test unknown action
	resp = sendSocketRequest(t, socketPath, SocketRequest{Action: "bogus"})
	if resp.OK {
		t.Error("bogus action should not be OK")
	}
}

func sendSocketRequest(t *testing.T, socketPath string, req SocketRequest) SocketResponse {
	t.Helper()

	conn, err := net.Dial("unix", socketPath)
	if err != nil {
		t.Fatalf("connect to socket: %v", err)
	}
	defer conn.Close()

	encoder := json.NewEncoder(conn)
	decoder := json.NewDecoder(conn)

	if err := encoder.Encode(req); err != nil {
		t.Fatalf("send request: %v", err)
	}

	var resp SocketResponse
	if err := decoder.Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	return resp
}

func TestWatcherToIndexFlow(t *testing.T) {
	dir := t.TempDir()

	// Start with one note
	writeFile(t, dir, "initial.md", "# Initial\n\n#start")

	idx := NewIndex(dir)
	idx.BuildFromDisk()

	if len(idx.AllNotes()) != 1 {
		t.Fatalf("initial notes = %d, want 1", len(idx.AllNotes()))
	}

	// Start watcher
	w := NewWatcher(dir, 100, nil)
	if err := w.Start(); err != nil {
		t.Fatal(err)
	}
	defer w.Stop()

	time.Sleep(50 * time.Millisecond)

	// Create a new note
	writeFile(t, dir, "added.md", "# Added\n\n[[initial]]\n\n#new")

	// Wait for watcher event
	select {
	case event := <-w.Events():
		if event.RelPath != "added.md" {
			t.Errorf("event relpath = %q, want added.md", event.RelPath)
		}
		// Update index (simulating what daemon does)
		idx.UpdateNote(event.RelPath)
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for watcher event")
	}

	// Verify index updated
	if len(idx.AllNotes()) != 2 {
		t.Fatalf("after add notes = %d, want 2", len(idx.AllNotes()))
	}

	// Verify backlinks updated
	bl := idx.GetBacklinks("initial.md")
	if len(bl) != 1 || bl[0] != "added.md" {
		t.Errorf("backlinks = %v, want [added.md]", bl)
	}
}
