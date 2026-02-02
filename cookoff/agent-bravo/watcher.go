// ABOUTME: Filesystem watcher using fsnotify. Watches the workdir for .md file
// ABOUTME: changes, debounces rapid saves, and sends events to sync.
package main

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

// WatchEvent represents a debounced file change
type WatchEvent struct {
	RelPath string
	Op      fsnotify.Op
}

// Watcher watches the workdir for markdown file changes
type Watcher struct {
	workdir    string
	debounceMs int
	ignore     []string
	events     chan WatchEvent
	done       chan struct{}
	watcher    *fsnotify.Watcher

	mu       sync.Mutex
	pending  map[string]fsnotify.Op
	selfMods map[string]time.Time // paths to ignore (self-triggered)
}

func NewWatcher(workdir string, debounceMs int, ignore []string) *Watcher {
	return &Watcher{
		workdir:    workdir,
		debounceMs: debounceMs,
		ignore:     ignore,
		events:     make(chan WatchEvent, 100),
		done:       make(chan struct{}),
		pending:    make(map[string]fsnotify.Op),
		selfMods:   make(map[string]time.Time),
	}
}

// Events returns the channel of debounced watch events
func (w *Watcher) Events() <-chan WatchEvent {
	return w.events
}

// IgnoreNext marks a path as self-modified so the next event is ignored
func (w *Watcher) IgnoreNext(relPath string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.selfMods[relPath] = time.Now()
}

// Start begins watching the workdir
func (w *Watcher) Start() error {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	w.watcher = watcher

	// Add the workdir and all subdirectories
	err = filepath.Walk(w.workdir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			return watcher.Add(path)
		}
		return nil
	})
	if err != nil {
		// Non-fatal — we at least watch the root
		watcher.Add(w.workdir)
	}

	go w.loop()
	return nil
}

// Stop halts the watcher
func (w *Watcher) Stop() {
	close(w.done)
	if w.watcher != nil {
		w.watcher.Close()
	}
}

func (w *Watcher) loop() {
	debounce := time.NewTicker(time.Duration(w.debounceMs) * time.Millisecond)
	defer debounce.Stop()

	for {
		select {
		case <-w.done:
			return

		case event, ok := <-w.watcher.Events:
			if !ok {
				return
			}
			w.handleEvent(event)

		case err, ok := <-w.watcher.Errors:
			if !ok {
				return
			}
			log.Printf("watcher error: %v", err)

		case <-debounce.C:
			w.flush()
		}
	}
}

func (w *Watcher) handleEvent(event fsnotify.Event) {
	// Only care about .md files
	if !strings.HasSuffix(event.Name, ".md") {
		// But watch new directories
		if event.Has(fsnotify.Create) {
			// Might be a new directory
			w.watcher.Add(event.Name)
		}
		return
	}

	relPath, err := filepath.Rel(w.workdir, event.Name)
	if err != nil {
		return
	}

	// Check ignore patterns
	if w.shouldIgnore(relPath) {
		return
	}

	// Check if this is a self-triggered modification
	w.mu.Lock()
	if t, ok := w.selfMods[relPath]; ok {
		if time.Since(t) < 2*time.Second {
			delete(w.selfMods, relPath)
			w.mu.Unlock()
			return
		}
		delete(w.selfMods, relPath)
	}

	w.pending[relPath] = event.Op
	w.mu.Unlock()
}

func (w *Watcher) flush() {
	w.mu.Lock()
	if len(w.pending) == 0 {
		w.mu.Unlock()
		return
	}
	batch := w.pending
	w.pending = make(map[string]fsnotify.Op)
	w.mu.Unlock()

	for relPath, op := range batch {
		select {
		case w.events <- WatchEvent{RelPath: relPath, Op: op}:
		default:
			log.Printf("watcher: event channel full, dropping %s", relPath)
		}
	}
}

func (w *Watcher) shouldIgnore(relPath string) bool {
	name := filepath.Base(relPath)
	for _, pattern := range w.ignore {
		if matched, _ := filepath.Match(pattern, name); matched {
			return true
		}
	}
	// Ignore hidden files/dirs
	if strings.HasPrefix(name, ".") {
		return true
	}
	return false
}
