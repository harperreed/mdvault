// ABOUTME: Sync engine that handles bidirectional sync between local workdir and Perkeep.
// ABOUTME: Implements local-to-remote upload, remote-to-local pull, and conflict resolution.
package sync

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/harperreed/mdvault/internal/domain"
	"github.com/harperreed/mdvault/internal/index"
	"github.com/harperreed/mdvault/internal/parser"
	"github.com/harperreed/mdvault/internal/perkeep"
)

// Engine handles synchronization between the local workdir and Perkeep storage.
type Engine struct {
	workdir     string
	conflictDir string
	storage     perkeep.Storage
	index       *index.Index
	mu          sync.RWMutex
	pathToRef   map[string]string // path -> permanodeRef mapping
	watcher     Suppressible      // watcher to suppress events during pull
}

// Suppressible is the interface for suppressing watcher events during sync pulls.
type Suppressible interface {
	Suppress(path string)
	Unsuppress(path string)
}

// New creates a new sync Engine.
func New(workdir string, storage perkeep.Storage, idx *index.Index) *Engine {
	return &Engine{
		workdir:     workdir,
		conflictDir: filepath.Join(workdir, ".mdvault", "conflicts"),
		storage:     storage,
		index:       idx,
		pathToRef:   make(map[string]string),
	}
}

// SetWatcher sets the suppressible watcher for event suppression during pulls.
func (e *Engine) SetWatcher(w Suppressible) {
	e.watcher = w
}

// HandleEvent processes a filesystem change event, syncing to Perkeep.
func (e *Engine) HandleEvent(ctx context.Context, event domain.WatchEvent) error {
	switch event.Op {
	case domain.OpCreate, domain.OpModify:
		return e.syncLocalToRemote(ctx, event.Path)
	case domain.OpDelete:
		return e.handleDelete(ctx, event.Path)
	case domain.OpRename:
		// Treat rename as delete old + create new
		return e.handleDelete(ctx, event.Path)
	default:
		return nil
	}
}

// PullRemote fetches all notes from Perkeep and writes newer ones to the workdir.
func (e *Engine) PullRemote(ctx context.Context) error {
	remoteNotes, err := e.storage.ListNotes(ctx)
	if err != nil {
		return fmt.Errorf("list remote notes: %w", err)
	}

	for _, remote := range remoteNotes {
		if remote.Path == "" {
			continue
		}

		localPath := filepath.Join(e.workdir, remote.Path)
		e.setPathRef(remote.Path, remote.PermanodeRef)

		// Check if local file exists
		localInfo, err := os.Stat(localPath)
		if err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("stat %s: %w", localPath, err)
		}

		if os.IsNotExist(err) {
			// Remote exists, local doesn't: pull
			if err := e.writeLocalFileSuppressed(remote.Path, localPath, remote.Content); err != nil {
				return fmt.Errorf("write %s: %w", remote.Path, err)
			}
			note := parser.NoteFromFile(remote.Path, remote.Content)
			note.PermanodeRef = remote.PermanodeRef
			note.ModTime = remote.ModTime
			e.index.Add(note)
			continue
		}

		// Both exist: check which is newer
		remoteModTime := remote.ModTime
		if localInfo.ModTime().Before(remoteModTime) {
			// Remote is newer: check for conflicts
			localContent, err := os.ReadFile(localPath)
			if err != nil {
				return fmt.Errorf("read local %s: %w", remote.Path, err)
			}

			if string(localContent) != remote.Content {
				// Conflict: save local version to conflict dir
				if err := e.saveConflict(remote.Path, localContent); err != nil {
					return fmt.Errorf("save conflict %s: %w", remote.Path, err)
				}
			}

			// Write remote version (last-write-wins)
			if err := e.writeLocalFileSuppressed(remote.Path, localPath, remote.Content); err != nil {
				return fmt.Errorf("write %s: %w", remote.Path, err)
			}
			note := parser.NoteFromFile(remote.Path, remote.Content)
			note.PermanodeRef = remote.PermanodeRef
			note.ModTime = remote.ModTime
			e.index.Add(note)
		}
	}

	return nil
}

// PathToRef returns the permanode reference for a given path.
func (e *Engine) PathToRef(path string) (string, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	ref, ok := e.pathToRef[path]
	return ref, ok
}

// setPathRef safely sets a path-to-ref mapping.
func (e *Engine) setPathRef(path, ref string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.pathToRef[path] = ref
}

// deletePathRef safely removes a path-to-ref mapping and returns the old ref.
func (e *Engine) deletePathRef(path string) (string, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	ref, ok := e.pathToRef[path]
	if ok {
		delete(e.pathToRef, path)
	}
	return ref, ok
}

// writeLocalFileSuppressed suppresses watcher events while writing a file from remote.
func (e *Engine) writeLocalFileSuppressed(relPath, absPath, content string) error {
	if e.watcher != nil {
		e.watcher.Suppress(relPath)
		defer e.watcher.Unsuppress(relPath)
	}
	return e.writeLocalFile(absPath, content)
}

// syncLocalToRemote reads a local file, parses it, and uploads to Perkeep.
func (e *Engine) syncLocalToRemote(ctx context.Context, relPath string) error {
	absPath := filepath.Join(e.workdir, relPath)

	content, err := os.ReadFile(absPath)
	if err != nil {
		return fmt.Errorf("read %s: %w", relPath, err)
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return fmt.Errorf("stat %s: %w", relPath, err)
	}

	note := parser.NoteFromFile(relPath, string(content))
	note.ModTime = info.ModTime()

	// Preserve existing permanode ref if we have one
	if ref, ok := e.PathToRef(relPath); ok {
		note.PermanodeRef = ref
	}

	ref, err := e.storage.PutNote(ctx, note)
	if err != nil {
		return fmt.Errorf("put note %s: %w", relPath, err)
	}

	note.PermanodeRef = ref
	e.setPathRef(relPath, ref)
	e.index.Add(note)

	return nil
}

// handleDelete removes a note from the index and optionally from storage.
func (e *Engine) handleDelete(ctx context.Context, relPath string) error {
	e.index.Remove(relPath)

	if ref, ok := e.deletePathRef(relPath); ok {
		if err := e.storage.DeleteNote(ctx, ref); err != nil {
			return fmt.Errorf("delete remote %s: %w", relPath, err)
		}
	}

	return nil
}

// writeLocalFile writes content to a file, creating parent directories as needed.
func (e *Engine) writeLocalFile(absPath string, content string) error {
	dir := filepath.Dir(absPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	return os.WriteFile(absPath, []byte(content), 0644)
}

// saveConflict saves a conflicting local version to the conflict directory.
func (e *Engine) saveConflict(relPath string, content []byte) error {
	timestamp := time.Now().Format("20060102-150405")
	ext := filepath.Ext(relPath)
	base := relPath[:len(relPath)-len(ext)]
	conflictPath := filepath.Join(e.conflictDir, fmt.Sprintf("%s.conflict-%s%s", base, timestamp, ext))

	dir := filepath.Dir(conflictPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	return os.WriteFile(conflictPath, content, 0644)
}
