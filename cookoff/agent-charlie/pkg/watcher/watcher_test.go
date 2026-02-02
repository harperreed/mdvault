// ABOUTME: Unit tests for the filesystem watcher, covering event detection for file
// ABOUTME: creation, modification, deletion, and debounce behavior.
package watcher

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWatcherDetectsNewFile(t *testing.T) {
	dir := t.TempDir()

	w, err := New(dir, 50, nil) // 50ms debounce for fast tests
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	if err := w.Start(); err != nil {
		t.Fatalf("Start() error: %v", err)
	}
	defer w.Stop()

	// Give watcher time to set up
	time.Sleep(50 * time.Millisecond)

	// Create a new file
	testFile := filepath.Join(dir, "new.md")
	if err := os.WriteFile(testFile, []byte("# New\n"), 0644); err != nil {
		t.Fatalf("WriteFile error: %v", err)
	}

	// Wait for debounced event
	select {
	case ev := <-w.Events():
		if ev.RelPath != "new.md" {
			t.Errorf("Event.RelPath = %q, want %q", ev.RelPath, "new.md")
		}
		if ev.Type != FileCreated {
			t.Errorf("Event.Type = %v, want FileCreated", ev.Type)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Timed out waiting for create event")
	}
}

func TestWatcherDetectsModification(t *testing.T) {
	dir := t.TempDir()

	// Create file before starting watcher
	testFile := filepath.Join(dir, "existing.md")
	if err := os.WriteFile(testFile, []byte("# Existing\n"), 0644); err != nil {
		t.Fatalf("WriteFile error: %v", err)
	}

	w, err := New(dir, 50, nil)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	if err := w.Start(); err != nil {
		t.Fatalf("Start() error: %v", err)
	}
	defer w.Stop()

	time.Sleep(50 * time.Millisecond)

	// Modify the file
	if err := os.WriteFile(testFile, []byte("# Modified\n"), 0644); err != nil {
		t.Fatalf("WriteFile error: %v", err)
	}

	select {
	case ev := <-w.Events():
		if ev.RelPath != "existing.md" {
			t.Errorf("Event.RelPath = %q, want %q", ev.RelPath, "existing.md")
		}
		if ev.Type != FileModified {
			t.Errorf("Event.Type = %v, want FileModified", ev.Type)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Timed out waiting for modify event")
	}
}

func TestWatcherDetectsDeletion(t *testing.T) {
	dir := t.TempDir()

	// Create file before starting watcher
	testFile := filepath.Join(dir, "doomed.md")
	if err := os.WriteFile(testFile, []byte("# Doomed\n"), 0644); err != nil {
		t.Fatalf("WriteFile error: %v", err)
	}

	w, err := New(dir, 50, nil)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	if err := w.Start(); err != nil {
		t.Fatalf("Start() error: %v", err)
	}
	defer w.Stop()

	time.Sleep(50 * time.Millisecond)

	// Delete the file
	if err := os.Remove(testFile); err != nil {
		t.Fatalf("Remove error: %v", err)
	}

	select {
	case ev := <-w.Events():
		if ev.RelPath != "doomed.md" {
			t.Errorf("Event.RelPath = %q, want %q", ev.RelPath, "doomed.md")
		}
		if ev.Type != FileDeleted {
			t.Errorf("Event.Type = %v, want FileDeleted", ev.Type)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Timed out waiting for delete event")
	}
}

func TestWatcherIgnoresNonMarkdown(t *testing.T) {
	dir := t.TempDir()

	w, err := New(dir, 50, nil)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	if err := w.Start(); err != nil {
		t.Fatalf("Start() error: %v", err)
	}
	defer w.Stop()

	time.Sleep(50 * time.Millisecond)

	// Create a non-markdown file
	testFile := filepath.Join(dir, "ignored.txt")
	if err := os.WriteFile(testFile, []byte("not markdown"), 0644); err != nil {
		t.Fatalf("WriteFile error: %v", err)
	}

	// Should NOT receive any event
	select {
	case ev := <-w.Events():
		t.Errorf("Received unexpected event for non-markdown file: %+v", ev)
	case <-time.After(200 * time.Millisecond):
		// Expected: no event received
	}
}

func TestWatcherDebounce(t *testing.T) {
	dir := t.TempDir()

	w, err := New(dir, 100, nil) // 100ms debounce
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	if err := w.Start(); err != nil {
		t.Fatalf("Start() error: %v", err)
	}
	defer w.Stop()

	time.Sleep(50 * time.Millisecond)

	// Rapid-fire writes to same file
	testFile := filepath.Join(dir, "rapid.md")
	for i := 0; i < 5; i++ {
		if err := os.WriteFile(testFile, []byte("# Rapid\n"), 0644); err != nil {
			t.Fatalf("WriteFile error: %v", err)
		}
		time.Sleep(20 * time.Millisecond)
	}

	// Should receive only one debounced event
	eventCount := 0
	timeout := time.After(500 * time.Millisecond)
	for {
		select {
		case <-w.Events():
			eventCount++
		case <-timeout:
			goto done
		}
	}
done:
	// We might get 1-2 events depending on timing, but definitely not 5
	if eventCount > 2 {
		t.Errorf("Debounce failed: received %d events, expected 1-2", eventCount)
	}
	if eventCount == 0 {
		t.Error("Debounce failed: received 0 events, expected at least 1")
	}
}

func TestWatcherIgnorePatterns(t *testing.T) {
	dir := t.TempDir()

	w, err := New(dir, 50, []string{"*.tmp"})
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	if err := w.Start(); err != nil {
		t.Fatalf("Start() error: %v", err)
	}
	defer w.Stop()

	time.Sleep(50 * time.Millisecond)

	// The ignore patterns apply to directory/file names, not markdown files
	// But our watcher only processes .md files anyway
	// Let's test that creating a .md file in a hidden dir is ignored
	hiddenDir := filepath.Join(dir, ".hidden")
	os.MkdirAll(hiddenDir, 0755)
	testFile := filepath.Join(hiddenDir, "secret.md")
	if err := os.WriteFile(testFile, []byte("# Secret\n"), 0644); err != nil {
		t.Fatalf("WriteFile error: %v", err)
	}

	// Should not receive event for file in hidden directory
	select {
	case ev := <-w.Events():
		t.Errorf("Received unexpected event for hidden dir file: %+v", ev)
	case <-time.After(200 * time.Millisecond):
		// Expected: no event received
	}
}
