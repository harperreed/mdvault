# Agent Bravo Results

## What Was Built

A working Go TUI markdown manager backed by Perkeep, in a flat single-package structure.
**33 tests passing**, project compiles cleanly, core features functional.

## Files

| File | Purpose |
|------|---------|
| `main.go` | CLI entrypoint — dispatches `tui` or `daemon` subcommands |
| `config.go` | TOML config loading with sane defaults |
| `index.go` | In-memory index: wiki-link + tag parsing, backlink graph, file tree |
| `watcher.go` | fsnotify watcher with debounce + self-modification ignore |
| `perkeep.go` | Perkeep HTTP client (permanode CRUD, blob upload, search) |
| `sync.go` | Sync orchestration (local -> Perkeep, note creation) |
| `daemon.go` | Daemon mode: watcher + sync + Unix socket API |
| `tui.go` | Bubbletea rendering (file tree, content, backlinks, tag picker) |
| `tui_model.go` | TUI state, Update/Init, keybinding dispatch |
| `editor.go` | $EDITOR shell-out command construction |
| `*_test.go` | Unit + integration tests (33 total) |

## What Works

- **Wiki-link parsing**: `[[link]]` extraction with deduplication, path/name resolution
- **Tag parsing**: `#tag` extraction (handles path separators, underscores, ignores numbers/headings)
- **Backlink graph**: Automatically computed, updates on file change
- **File tree**: Hierarchical tree with directories, flattened for TUI display
- **Filesystem watcher**: Debounced events, ignore patterns, self-modification detection
- **Perkeep client**: HTTP-based permanode creation, blob upload, attribute claims, search
- **Sync**: Upload notes with title/tags/content to Perkeep permanodes
- **Daemon mode**: Watches workdir, updates index, syncs to Perkeep, serves Unix socket API
- **TUI**: Full bubbletea app with:
  - File tree navigation (j/k/enter)
  - Note content display with wiki-link/tag highlighting
  - Backlinks panel
  - Inline edit mode (textarea, ESC to save)
  - $EDITOR shell-out (E key)
  - Tag filter picker (t key)
  - New note creation (n key)
  - Tab to switch panels
- **Unix socket protocol**: JSON request/response for TUI-daemon communication

## What's Missing / Stretch Goals Not Reached

- **Bidirectional sync (pull on startup)**: Not implemented. Only pushes local -> Perkeep.
- **Conflict resolution**: No `.mdfriend/conflicts/` directory handling.
- **Directory toggle/collapse**: Directories are always expanded in the tree.
- **Cursor-aware link following**: Currently follows the first link in the note, not link at cursor position.
- **Fuzzy search**: Not in v1 scope anyway.
- **TUI connecting to separate daemon**: TUI currently runs standalone with its own index. Socket client for TUI is scaffolded but not wired (TUI just builds index directly).

## Architectural Decisions (Diverging from Design)

1. **Flat package, no `pkg/` directories**: Single `main` package. Fewer files, less indirection, faster to build and reason about. Trade-off: no reusable library packages.

2. **Perkeep via HTTP, not Go client libs**: Used raw HTTP calls to the Perkeep API instead of importing `perkeep.org/pkg/...`. The official libs are heavy, version-pinned, and have transitive dependency issues. HTTP is simpler and testable with httptest.

3. **TUI runs standalone**: Rather than requiring a separate daemon process, the TUI builds its own index in-process. The daemon is available for background sync, but not required for TUI to function. This means you can just run `mdfriend` and it works.

4. **Unix socket is simple JSON**: No protobuf, no gRPC. One JSON object per request, one per response. Good enough for local IPC.

5. **No persistence of permanode mapping**: The index is rebuilt from disk on every start. Permanode refs are lost between sessions. A future version should persist a `.mdfriend/state.json` mapping file paths to permanode refs.

## Test Coverage

- **Unit tests**: index parsing (links, tags, titles), config loading, editor commands, perkeep client (with httptest mock server), sync operations
- **Integration tests**: Full workflow (multi-file knowledge base with cross-links), daemon socket protocol, watcher-to-index pipeline
- **33 tests total, all passing**

## Build & Run

```bash
go build -o mdfriend .
./mdfriend           # starts TUI (default)
./mdfriend tui       # same as above
./mdfriend daemon    # starts background sync daemon
```
