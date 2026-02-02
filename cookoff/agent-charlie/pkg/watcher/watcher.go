// ABOUTME: Filesystem watcher that monitors a directory for markdown file changes using fsnotify.
// ABOUTME: Debounces rapid saves and emits change events for the index to process.
package watcher

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

// EventType describes the kind of filesystem change observed.
type EventType int

const (
	// FileCreated indicates a new markdown file was created.
	FileCreated EventType = iota
	// FileModified indicates an existing markdown file was modified.
	FileModified
	// FileDeleted indicates a markdown file was deleted.
	FileDeleted
)

// Event represents a debounced filesystem change event.
type Event struct {
	RelPath   string
	Type      EventType
	Timestamp time.Time
}

// Watcher monitors a directory tree for markdown file changes.
type Watcher struct {
	root       string
	debounceMs int
	ignore     []string
	fsWatcher  *fsnotify.Watcher
	events     chan Event
	done       chan struct{}
	mu         sync.Mutex
	pending    map[string]*pendingEvent
}

type pendingEvent struct {
	event Event
	timer *time.Timer
}

// New creates a new Watcher for the given root directory.
func New(root string, debounceMs int, ignore []string) (*Watcher, error) {
	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	w := &Watcher{
		root:       root,
		debounceMs: debounceMs,
		ignore:     ignore,
		fsWatcher:  fsw,
		events:     make(chan Event, 100),
		done:       make(chan struct{}),
		pending:    make(map[string]*pendingEvent),
	}

	return w, nil
}

// Events returns the channel of debounced file change events.
func (w *Watcher) Events() <-chan Event {
	return w.events
}

// Start begins watching the root directory and all subdirectories.
func (w *Watcher) Start() error {
	// Walk the root and add all directories
	err := filepath.Walk(w.root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			if w.shouldIgnore(info.Name()) {
				return filepath.SkipDir
			}
			return w.fsWatcher.Add(path)
		}
		return nil
	})
	if err != nil {
		return err
	}

	go w.loop()
	return nil
}

// Stop stops the watcher and cleans up resources.
func (w *Watcher) Stop() error {
	close(w.done)
	return w.fsWatcher.Close()
}

func (w *Watcher) loop() {
	for {
		select {
		case <-w.done:
			return
		case ev, ok := <-w.fsWatcher.Events:
			if !ok {
				return
			}
			w.handleFsEvent(ev)
		case _, ok := <-w.fsWatcher.Errors:
			if !ok {
				return
			}
			// Log error but continue watching
		}
	}
}

func (w *Watcher) handleFsEvent(ev fsnotify.Event) {
	// Only care about markdown files
	if !strings.HasSuffix(ev.Name, ".md") {
		// But if it's a new directory, watch it
		if ev.Has(fsnotify.Create) {
			if info, err := os.Stat(ev.Name); err == nil && info.IsDir() {
				if !w.shouldIgnore(info.Name()) {
					w.fsWatcher.Add(ev.Name)
				}
			}
		}
		return
	}

	relPath, err := filepath.Rel(w.root, ev.Name)
	if err != nil {
		return
	}

	if w.shouldIgnorePath(relPath) {
		return
	}

	var eventType EventType
	switch {
	case ev.Has(fsnotify.Create):
		eventType = FileCreated
	case ev.Has(fsnotify.Write):
		eventType = FileModified
	case ev.Has(fsnotify.Remove) || ev.Has(fsnotify.Rename):
		eventType = FileDeleted
	default:
		return
	}

	w.debounce(relPath, eventType)
}

func (w *Watcher) debounce(relPath string, eventType EventType) {
	w.mu.Lock()
	defer w.mu.Unlock()

	event := Event{
		RelPath:   relPath,
		Type:      eventType,
		Timestamp: time.Now(),
	}

	if existing, ok := w.pending[relPath]; ok {
		existing.timer.Stop()
		existing.event = event
		existing.timer = time.AfterFunc(time.Duration(w.debounceMs)*time.Millisecond, func() {
			w.flush(relPath)
		})
	} else {
		w.pending[relPath] = &pendingEvent{
			event: event,
			timer: time.AfterFunc(time.Duration(w.debounceMs)*time.Millisecond, func() {
				w.flush(relPath)
			}),
		}
	}
}

func (w *Watcher) flush(relPath string) {
	w.mu.Lock()
	pe, ok := w.pending[relPath]
	if ok {
		delete(w.pending, relPath)
	}
	w.mu.Unlock()

	if ok {
		select {
		case w.events <- pe.event:
		case <-w.done:
		}
	}
}

func (w *Watcher) shouldIgnore(name string) bool {
	if strings.HasPrefix(name, ".") {
		return true
	}
	for _, pattern := range w.ignore {
		if matched, _ := filepath.Match(pattern, name); matched {
			return true
		}
	}
	return false
}

func (w *Watcher) shouldIgnorePath(relPath string) bool {
	parts := strings.Split(relPath, string(os.PathSeparator))
	for _, part := range parts {
		if w.shouldIgnore(part) {
			return true
		}
	}
	return false
}
