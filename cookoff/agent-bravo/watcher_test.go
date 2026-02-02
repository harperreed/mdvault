// ABOUTME: Unit tests for the filesystem watcher. Tests debouncing, ignore
// ABOUTME: patterns, and self-modification detection.
package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWatcherDetectsNewFile(t *testing.T) {
	dir := t.TempDir()

	w := NewWatcher(dir, 100, []string{"*.tmp"})
	if err := w.Start(); err != nil {
		t.Fatal(err)
	}
	defer w.Stop()

	// Give watcher time to initialize
	time.Sleep(50 * time.Millisecond)

	// Create a new .md file
	testFile := filepath.Join(dir, "test.md")
	if err := os.WriteFile(testFile, []byte("# Test"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Wait for debounced event
	select {
	case event := <-w.Events():
		if event.RelPath != "test.md" {
			t.Errorf("got relpath %q, want test.md", event.RelPath)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for event")
	}
}

func TestWatcherIgnoresNonMd(t *testing.T) {
	dir := t.TempDir()

	w := NewWatcher(dir, 100, nil)
	if err := w.Start(); err != nil {
		t.Fatal(err)
	}
	defer w.Stop()

	time.Sleep(50 * time.Millisecond)

	// Create a non-md file
	testFile := filepath.Join(dir, "test.txt")
	if err := os.WriteFile(testFile, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Should not get an event
	select {
	case event := <-w.Events():
		t.Errorf("got unexpected event for %s", event.RelPath)
	case <-time.After(500 * time.Millisecond):
		// Good, no event
	}
}

func TestWatcherIgnoresPatterns(t *testing.T) {
	dir := t.TempDir()

	w := NewWatcher(dir, 100, []string{".DS_Store"})
	if err := w.Start(); err != nil {
		t.Fatal(err)
	}
	defer w.Stop()

	time.Sleep(50 * time.Millisecond)

	// Create ignored file (even with .md, the base name matches)
	testFile := filepath.Join(dir, ".hidden.md")
	if err := os.WriteFile(testFile, []byte("# Hidden"), 0o644); err != nil {
		t.Fatal(err)
	}

	select {
	case event := <-w.Events():
		t.Errorf("got unexpected event for %s", event.RelPath)
	case <-time.After(500 * time.Millisecond):
		// Good, hidden files are ignored
	}
}

func TestWatcherDebounces(t *testing.T) {
	dir := t.TempDir()

	w := NewWatcher(dir, 200, nil)
	if err := w.Start(); err != nil {
		t.Fatal(err)
	}
	defer w.Stop()

	time.Sleep(50 * time.Millisecond)

	// Create file
	testFile := filepath.Join(dir, "test.md")
	os.WriteFile(testFile, []byte("v1"), 0o644)
	time.Sleep(20 * time.Millisecond)
	os.WriteFile(testFile, []byte("v2"), 0o644)
	time.Sleep(20 * time.Millisecond)
	os.WriteFile(testFile, []byte("v3"), 0o644)

	// Should get only one event (debounced)
	select {
	case event := <-w.Events():
		if event.RelPath != "test.md" {
			t.Errorf("got relpath %q, want test.md", event.RelPath)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for event")
	}

	// Should not get more events immediately
	select {
	case event := <-w.Events():
		t.Errorf("got extra event for %s (expected debounce)", event.RelPath)
	case <-time.After(500 * time.Millisecond):
		// Good
	}
}

func TestWatcherSelfIgnore(t *testing.T) {
	dir := t.TempDir()

	w := NewWatcher(dir, 100, nil)
	if err := w.Start(); err != nil {
		t.Fatal(err)
	}
	defer w.Stop()

	time.Sleep(50 * time.Millisecond)

	// Mark file as self-modified before writing
	w.IgnoreNext("self.md")

	testFile := filepath.Join(dir, "self.md")
	if err := os.WriteFile(testFile, []byte("# Self"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Should not get event for self-modified file
	select {
	case event := <-w.Events():
		t.Errorf("got event for self-modified file: %s", event.RelPath)
	case <-time.After(500 * time.Millisecond):
		// Good
	}
}
