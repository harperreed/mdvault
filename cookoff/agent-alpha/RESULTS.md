# mdfriend — Agent Alpha Results (Clean Architecture)

## Summary

Built a complete, compiling, test-passing implementation of mdfriend: a Go TUI markdown manager backed by Perkeep. The architecture focuses on clear package boundaries, interfaces, dependency injection, and testability.

## What Works

### Core Features (all implemented)
- **Daemon mode**: Watches filesystem for markdown changes, syncs to Perkeep, serves index state over Unix socket
- **TUI with file tree**: Navigate folders/files, expand/collapse directories, keyboard shortcuts (j/k/enter/h)
- **Wiki-link parsing**: Extracts `[[target]]` and `[[target|display]]` syntax with line/column info
- **Backlinks**: In-memory graph of what links to what, always visible in TUI
- **Tag parsing/filtering**: Extracts `#tags` from content, tag picker in TUI for filtering
- **Inline editor**: Bubbletea textarea with Ctrl+S save and Esc cancel
- **$EDITOR shell-out**: `E` key launches external editor via `tea.ExecProcess`
- **Create note**: `n` key prompts for path, creates file with title template
- **Bidirectional sync**: Local-to-remote on file change, remote-to-local on startup pull
- **Conflict resolution**: Last-write-wins with conflict copies saved to `.mdfriend/conflicts/`
- **Config loading**: TOML config from `~/.config/mdfriend/config.toml` with sensible defaults
- **Debounced file watching**: fsnotify with configurable debounce window

### Architecture
- **11 packages with tests** (all passing)
- **55+ test cases** covering parser, index, watcher, perkeep, sync, daemon, and all TUI components
- **Clean interfaces**: `Storage` interface for Perkeep, `MockStorage` for testing
- **No global state**: All dependencies injected via constructors
- **Thread-safe index**: RWMutex-protected concurrent access

## Test Results

```
ok  internal/config       - 5 tests
ok  internal/daemon       - 8 tests
ok  internal/index        - 12 tests
ok  internal/parser       - 18 tests
ok  internal/perkeep      - 8 tests
ok  internal/sync         - 6 tests
ok  internal/tui          - 6 tests
ok  internal/tui/backlinks - 6 tests
ok  internal/tui/editor   - 9 tests
ok  internal/tui/filetree - 9 tests
ok  internal/tui/viewer   - 6 tests
ok  internal/watcher      - 6 tests
```

## Package Structure

```
internal/
├── config/     — TOML config loading, defaults, home expansion
├── domain/     — Core types: Note, WikiLink, FileNode, WatchEvent
├── parser/     — Markdown parsing: links, tags, title extraction
├── index/      — In-memory index: file tree, backlink graph, tag index
├── watcher/    — fsnotify wrapper with debouncing and pattern ignore
├── perkeep/    — Storage interface + HTTP client + MockStorage
├── sync/       — Bidirectional sync engine with conflict resolution
├── daemon/     — Unix socket server + client for TUI communication
└── tui/        — Bubbletea app with subcomponents
    ├── filetree/  — Navigable file tree with expand/collapse
    ├── viewer/    — Content display with wiki-link/tag highlighting
    ├── editor/    — Inline textarea + external editor support
    └── backlinks/ — Backlinks panel with selection
```

## What's Missing / Not Fully Implemented

1. **Perkeep integration is untested against a real server** — The HTTP client matches Perkeep's API structure but hasn't been validated against a live instance. The MockStorage covers the interface behavior.

2. **Remote-to-local pull needs real Perkeep** — The sync.PullRemote logic works against MockStorage but the actual Perkeep search/describe API responses may differ.

3. **Fuzzy search** — Explicitly marked as v2 in the design doc, not implemented.

4. **Graph visualization** — v2 feature, not implemented.

5. **Multiple workdirs** — v2 feature, not implemented.

6. **Asset blob uploads** — The design mentions uploading referenced images/PDFs. Not implemented in v1.

## Architectural Decisions Different from Design

1. **`internal/` over `pkg/`**: Used `internal/` instead of `pkg/` since these packages are not meant to be imported by external code. This is more idiomatic Go.

2. **Daemon socket protocol**: Used simple JSON request/response over Unix socket instead of a full RPC framework. Keeps it simple and dependency-light.

3. **No Perkeep Go client library import**: Instead of importing `perkeep.org/pkg/client` directly (which brings a huge dependency tree), I wrote a thin HTTP client that speaks Perkeep's REST API. This makes the binary smaller and builds faster.

4. **Index is owned by daemon, not a separate process**: Rather than the index being a standalone service, it lives inside the daemon process. The TUI queries it via the socket. Simpler deployment.

5. **Backlink resolution is relative**: Wiki-links without path separators resolve relative to the source note's directory (e.g., `[[note]]` in `folder/a.md` resolves to `folder/note.md`). Links with path separators are treated as workdir-relative.

6. **File tree uses domain.FileNode.Expanded state**: The tree expansion state lives on the FileNode struct itself, making it trivial to serialize/restore if needed.

## How to Run

```bash
# Build
go build -o mdfriend ./cmd/mdfriend/

# Start daemon (requires notes directory)
./mdfriend daemon

# In another terminal, launch TUI
./mdfriend tui
```

## Dependencies

- `github.com/charmbracelet/bubbletea` v1.3.10
- `github.com/charmbracelet/bubbles` v0.21.0
- `github.com/charmbracelet/lipgloss` v1.1.0
- `github.com/fsnotify/fsnotify` v1.9.0
- `github.com/BurntSushi/toml` v1.6.0
