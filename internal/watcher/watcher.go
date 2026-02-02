// ABOUTME: Filesystem watcher that monitors a workdir for markdown file changes.
// ABOUTME: Uses fsnotify with debouncing to emit WatchEvents on a channel.
package watcher

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/harperreed/mdvault/internal/domain"
)

// Watcher monitors a directory for filesystem changes to markdown files.
type Watcher struct {
	workdir      string
	debounceMs   int
	events       chan domain.WatchEvent
	fsWatcher    *fsnotify.Watcher
	ignore       []string
	stopOnce     sync.Once
	done         chan struct{}
	suppressMu   sync.RWMutex
	suppressed   map[string]struct{} // paths to suppress events for
}

// New creates a new Watcher for the given workdir.
func New(workdir string, debounceMs int, ignore []string) (*Watcher, error) {
	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	return &Watcher{
		workdir:    workdir,
		debounceMs: debounceMs,
		events:     make(chan domain.WatchEvent, 100),
		fsWatcher:  fsw,
		ignore:     ignore,
		done:       make(chan struct{}),
		suppressed: make(map[string]struct{}),
	}, nil
}

// Suppress prevents events for the given relative path from being emitted.
func (w *Watcher) Suppress(path string) {
	w.suppressMu.Lock()
	defer w.suppressMu.Unlock()
	w.suppressed[path] = struct{}{}
}

// Unsuppress re-enables events for the given relative path.
func (w *Watcher) Unsuppress(path string) {
	w.suppressMu.Lock()
	defer w.suppressMu.Unlock()
	delete(w.suppressed, path)
}

// isSuppressed checks if events for a path are currently suppressed.
func (w *Watcher) isSuppressed(path string) bool {
	w.suppressMu.RLock()
	defer w.suppressMu.RUnlock()
	_, ok := w.suppressed[path]
	return ok
}

// Events returns the channel that emits filesystem change events.
func (w *Watcher) Events() <-chan domain.WatchEvent {
	return w.events
}

// Start begins watching the workdir for changes. Blocks until context is cancelled.
func (w *Watcher) Start(ctx context.Context) error {
	// Add all directories recursively
	if err := w.addDirs(w.workdir); err != nil {
		return err
	}

	go w.loop(ctx)
	return nil
}

// Stop stops the watcher and closes all resources.
func (w *Watcher) Stop() error {
	var err error
	w.stopOnce.Do(func() {
		close(w.done)
		err = w.fsWatcher.Close()
	})
	return err
}

// loop is the main event loop that debounces fsnotify events.
func (w *Watcher) loop(ctx context.Context) {
	defer close(w.events)

	// Debounce: collect events over the debounce window before emitting
	pending := make(map[string]domain.WatchOp)
	debounce := time.Duration(w.debounceMs) * time.Millisecond
	timer := time.NewTimer(debounce)
	timer.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-w.done:
			return
		case event, ok := <-w.fsWatcher.Events:
			if !ok {
				return
			}

			relPath, err := filepath.Rel(w.workdir, event.Name)
			if err != nil {
				continue
			}

			// Only care about .md files
			if !strings.HasSuffix(relPath, ".md") {
				// But watch new directories
				if event.Has(fsnotify.Create) {
					if info, err := os.Stat(event.Name); err == nil && info.IsDir() {
						w.fsWatcher.Add(event.Name)
					}
				}
				continue
			}

			// Check ignore patterns
			if w.shouldIgnore(relPath) {
				continue
			}

			// Check if the path is suppressed (e.g. during sync pull)
			if w.isSuppressed(relPath) {
				continue
			}

			op := convertOp(event.Op)
			pending[relPath] = op

			// Drain the timer before resetting to avoid stale fires
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timer.Reset(debounce)

		case <-timer.C:
			w.flush(pending)
			pending = make(map[string]domain.WatchOp)

		case err, ok := <-w.fsWatcher.Errors:
			if !ok {
				return
			}
			_ = err // Log in production
		}
	}
}

// flush sends all pending events.
func (w *Watcher) flush(pending map[string]domain.WatchOp) {
	for path, op := range pending {
		select {
		case w.events <- domain.WatchEvent{Path: path, Op: op}:
		default:
			// Channel full, drop event (shouldn't happen with buffered channel)
		}
	}
}

// addDirs recursively adds all directories under root to the fsnotify watcher.
func (w *Watcher) addDirs(root string) error {
	return filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if strings.HasPrefix(info.Name(), ".") && path != root {
				return filepath.SkipDir
			}
			return w.fsWatcher.Add(path)
		}
		return nil
	})
}

// shouldIgnore checks if a path matches any ignore pattern.
func (w *Watcher) shouldIgnore(path string) bool {
	base := filepath.Base(path)
	for _, pattern := range w.ignore {
		if matched, _ := filepath.Match(pattern, base); matched {
			return true
		}
	}
	return false
}

// convertOp converts an fsnotify.Op to a domain.WatchOp.
func convertOp(op fsnotify.Op) domain.WatchOp {
	switch {
	case op.Has(fsnotify.Create):
		return domain.OpCreate
	case op.Has(fsnotify.Remove):
		return domain.OpDelete
	case op.Has(fsnotify.Rename):
		return domain.OpRename
	default:
		return domain.OpModify
	}
}
