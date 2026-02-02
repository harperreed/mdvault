// ABOUTME: Core domain types for mdfriend - Note, WikiLink, Tag, and FileNode.
// ABOUTME: These types define the data model shared across all packages.
package domain

import "time"

// Note represents a single markdown note in the knowledge base.
type Note struct {
	// Path is the relative path from the workdir root (e.g. "folder/note.md")
	Path string `json:"path"`

	// Title is extracted from the first H1 heading or derived from filename
	Title string `json:"title"`

	// Content is the raw markdown content of the note
	Content string `json:"content"`

	// Tags are hashtags found in the note content
	Tags []string `json:"tags"`

	// OutgoingLinks are wiki-links found in the note content
	OutgoingLinks []WikiLink `json:"outgoing_links"`

	// PermanodeRef is the Perkeep permanode reference for this note
	PermanodeRef string `json:"permanode_ref,omitempty"`

	// ModTime is the last modification time of the file
	ModTime time.Time `json:"mod_time"`
}

// WikiLink represents a parsed [[wiki-link]] reference in a note.
type WikiLink struct {
	// Target is the resolved path that this link points to
	Target string `json:"target"`

	// Display is the display text (if different from target, e.g. [[target|display]])
	Display string `json:"display,omitempty"`

	// Line is the line number where this link appears (1-indexed)
	Line int `json:"line"`

	// Column is the column where the link starts (0-indexed)
	Column int `json:"column"`
}

// FileNode represents a node in the file tree (either a directory or file).
type FileNode struct {
	// Name is the base name of this node
	Name string `json:"name"`

	// Path is the full relative path from workdir root
	Path string `json:"path"`

	// IsDir indicates whether this node is a directory
	IsDir bool `json:"is_dir"`

	// Children are the child nodes (only populated for directories)
	Children []*FileNode `json:"children,omitempty"`

	// Expanded indicates whether this directory is expanded in the TUI
	Expanded bool `json:"expanded,omitempty"`
}

// WatchEvent represents a filesystem change detected by the watcher.
type WatchEvent struct {
	// Path is the relative path of the changed file
	Path string

	// Op is the type of operation that occurred
	Op WatchOp
}

// WatchOp represents the type of filesystem operation.
type WatchOp int

const (
	// OpCreate indicates a new file was created
	OpCreate WatchOp = iota
	// OpModify indicates a file was modified
	OpModify
	// OpDelete indicates a file was deleted
	OpDelete
	// OpRename indicates a file was renamed
	OpRename
)

// String returns a human-readable representation of the watch operation.
func (op WatchOp) String() string {
	switch op {
	case OpCreate:
		return "create"
	case OpModify:
		return "modify"
	case OpDelete:
		return "delete"
	case OpRename:
		return "rename"
	default:
		return "unknown"
	}
}
