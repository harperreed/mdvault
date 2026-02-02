# mdfriend Implementation Plan — Agent Alpha (Clean Architecture)

## Philosophy

- **Interfaces first**: Every package boundary is defined by an interface
- **Dependency injection**: No package reaches out to create its own dependencies
- **Testability**: Every component can be tested in isolation with mocks
- **Explicit over magic**: No init() functions, no global state, clear constructors

## Package Structure

```
github.com/harper/mdfriend/
├── cmd/
│   └── mdfriend/          # Main binary entry point
│       └── main.go
├── internal/
│   ├── config/            # Configuration loading (TOML)
│   ├── domain/            # Core domain types (Note, Link, Tag, Index)
│   ├── parser/            # Markdown parsing (wiki-links, tags, title extraction)
│   ├── index/             # In-memory index (file tree, backlinks, tag graph)
│   ├── watcher/           # Filesystem watcher (fsnotify wrapper)
│   ├── perkeep/           # Perkeep client wrapper (permanode CRUD)
│   ├── sync/              # Sync engine (local<->perkeep, conflict resolution)
│   ├── daemon/            # Daemon mode (unix socket server, wires watcher+sync)
│   └── tui/               # Bubbletea TUI
│       ├── app.go         # Root model
│       ├── filetree/      # File tree component
│       ├── viewer/        # Note content viewer
│       ├── editor/        # Inline editor component
│       └── backlinks/     # Backlinks panel
├── go.mod
├── go.sum
├── PLAN.md
└── RESULTS.md
```

## Implementation Order

### Phase 1: Foundation (domain + parser + config)
1. Initialize Go module
2. Define domain types: Note, WikiLink, Tag, FileNode
3. Implement markdown parser: extract wiki-links, tags, title
4. Implement config loading from TOML
5. Write tests for parser and config

### Phase 2: Index
6. Build in-memory index: file scanning, note registration
7. Backlink graph construction from parsed links
8. Tag index for filtering
9. Write tests for index operations

### Phase 3: Watcher
10. Implement fsnotify wrapper with debouncing
11. Event channel for detected changes
12. Write tests (using temp directories)

### Phase 4: Perkeep Client
13. Implement Perkeep client interface
14. Permanode CRUD operations
15. Blob upload/download
16. Write tests with mock HTTP server

### Phase 5: Sync Engine
17. Local-to-remote sync (detect changes, upload)
18. Remote-to-local sync (pull on startup)
19. Conflict resolution (last-write-wins + conflict dir)
20. Write tests

### Phase 6: Daemon
21. Unix socket server
22. Wire watcher + sync + index
23. API: list notes, get note, get backlinks, get tags
24. Write tests

### Phase 7: TUI
25. Root app model with layout
26. File tree component (navigate, expand/collapse)
27. Note viewer (render content, highlight links)
28. Backlinks panel
29. Tag filter
30. Inline editor (textarea)
31. $EDITOR shell-out
32. Create new note flow

### Phase 8: CLI Entry Point
33. Wire everything together in main.go
34. `mdfriend daemon` subcommand
35. `mdfriend tui` subcommand

## Key Interfaces

```go
// Storage abstracts Perkeep operations
type Storage interface {
    PutNote(ctx context.Context, note *domain.Note) (string, error)
    GetNote(ctx context.Context, permanodeRef string) (*domain.Note, error)
    ListNotes(ctx context.Context) ([]*domain.Note, error)
    DeleteNote(ctx context.Context, permanodeRef string) error
}

// Index provides note lookup and graph queries
type Index interface {
    Add(note *domain.Note) error
    Remove(path string) error
    Get(path string) (*domain.Note, bool)
    ListAll() []*domain.Note
    BacklinksFor(path string) []string
    NotesWithTag(tag string) []*domain.Note
    AllTags() []string
    FileTree() *domain.FileNode
}

// Watcher emits filesystem change events
type Watcher interface {
    Start(ctx context.Context) error
    Events() <-chan WatchEvent
    Stop() error
}

// DaemonClient is used by TUI to query daemon state
type DaemonClient interface {
    ListNotes() ([]*domain.Note, error)
    GetNote(path string) (*domain.Note, error)
    GetBacklinks(path string) ([]string, error)
    GetTags() ([]string, error)
    SaveNote(path string, content []byte) error
    CreateNote(path string) error
}
```

## Testing Strategy

- **Unit tests**: Every package gets `_test.go` files
- **Parser tests**: Known markdown inputs -> expected links/tags/title
- **Index tests**: Add/remove notes, verify backlinks and tag queries
- **Watcher tests**: Use temp dirs, write files, verify events
- **Sync tests**: Mock storage + filesystem, verify correct operations
- **TUI tests**: Test model update functions (bubbletea patterns)

## Dependencies

- `github.com/charmbracelet/bubbletea` — TUI framework
- `github.com/charmbracelet/bubbles` — TUI components (textarea, viewport)
- `github.com/charmbracelet/lipgloss` — TUI styling
- `github.com/fsnotify/fsnotify` — File watching
- `github.com/BurntSushi/toml` — Config parsing
- `perkeep.org/pkg/client` — Perkeep client (if available, else HTTP wrapper)
