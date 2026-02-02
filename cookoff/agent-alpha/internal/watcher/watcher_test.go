// ABOUTME: Tests for the filesystem watcher - event detection and debouncing.
// ABOUTME: Uses temporary directories to verify create/modify/delete detection.
package watcher

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/harper/mdfriend/internal/domain"
)

func TestWatcherDetectsCreate(t *testing.T) {
	dir := t.TempDir()

	w, err := New(dir, 50, nil)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	defer w.Stop()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := w.Start(ctx); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	// Create a markdown file
	testFile := filepath.Join(dir, "test.md")
	if err := os.WriteFile(testFile, []byte("# Test"), 0644); err != nil {
		t.Fatal(err)
	}

	// Wait for debounce + processing
	select {
	case event := <-w.Events():
		if event.Path != "test.md" {
			t.Errorf("event.Path = %q, want %q", event.Path, "test.md")
		}
		if event.Op != domain.OpCreate {
			t.Errorf("event.Op = %v, want OpCreate", event.Op)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for create event")
	}
}

func TestWatcherDetectsModify(t *testing.T) {
	dir := t.TempDir()

	// Create file before watching
	testFile := filepath.Join(dir, "existing.md")
	if err := os.WriteFile(testFile, []byte("# Original"), 0644); err != nil {
		t.Fatal(err)
	}

	w, err := New(dir, 50, nil)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	defer w.Stop()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := w.Start(ctx); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	// Small delay to ensure watcher is ready
	time.Sleep(100 * time.Millisecond)

	// Modify the file
	if err := os.WriteFile(testFile, []byte("# Modified"), 0644); err != nil {
		t.Fatal(err)
	}

	select {
	case event := <-w.Events():
		if event.Path != "existing.md" {
			t.Errorf("event.Path = %q, want %q", event.Path, "existing.md")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for modify event")
	}
}

func TestWatcherIgnoresNonMarkdown(t *testing.T) {
	dir := t.TempDir()

	w, err := New(dir, 50, nil)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	defer w.Stop()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := w.Start(ctx); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	// Create a non-markdown file
	if err := os.WriteFile(filepath.Join(dir, "test.txt"), []byte("not md"), 0644); err != nil {
		t.Fatal(err)
	}

	// Also create a markdown file to verify we get that one
	time.Sleep(100 * time.Millisecond)
	if err := os.WriteFile(filepath.Join(dir, "real.md"), []byte("# Real"), 0644); err != nil {
		t.Fatal(err)
	}

	select {
	case event := <-w.Events():
		if event.Path != "real.md" {
			t.Errorf("event.Path = %q, want %q (should skip .txt)", event.Path, "real.md")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for event")
	}
}

func TestWatcherIgnoresPatterns(t *testing.T) {
	dir := t.TempDir()

	w, err := New(dir, 50, []string{"*.tmp"})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	defer w.Stop()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := w.Start(ctx); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	// shouldIgnore should match *.tmp pattern
	if !w.shouldIgnore("test.tmp") {
		t.Error("shouldIgnore should match *.tmp")
	}
	if w.shouldIgnore("test.md") {
		t.Error("shouldIgnore should not match .md files")
	}
}

func TestWatcherSubdirectory(t *testing.T) {
	dir := t.TempDir()
	subdir := filepath.Join(dir, "sub")
	if err := os.Mkdir(subdir, 0755); err != nil {
		t.Fatal(err)
	}

	w, err := New(dir, 50, nil)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	defer w.Stop()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := w.Start(ctx); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	// Create a file in the subdirectory
	testFile := filepath.Join(subdir, "deep.md")
	if err := os.WriteFile(testFile, []byte("# Deep"), 0644); err != nil {
		t.Fatal(err)
	}

	select {
	case event := <-w.Events():
		expected := filepath.Join("sub", "deep.md")
		if event.Path != expected {
			t.Errorf("event.Path = %q, want %q", event.Path, expected)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for subdirectory event")
	}
}

func TestConvertOp(t *testing.T) {
	tests := []struct {
		name string
		op   fsnotify.Op
		want domain.WatchOp
	}{
		{"create", fsnotify.Create, domain.OpCreate},
		{"remove", fsnotify.Remove, domain.OpDelete},
		{"rename", fsnotify.Rename, domain.OpRename},
		{"write", fsnotify.Write, domain.OpModify},
		{"chmod", fsnotify.Chmod, domain.OpModify},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := convertOp(tt.op)
			if got != tt.want {
				t.Errorf("convertOp(%v) = %v, want %v", tt.op, got, tt.want)
			}
		})
	}
}
