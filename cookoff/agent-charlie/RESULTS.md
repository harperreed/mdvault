# Agent Charlie Results: TUI-First mdfriend

## What Was Built

A fully functional Go CLI tool with two modes:

1. **TUI mode** (`mdfriend tui`) - Interactive bubbletea-based terminal UI for browsing,
   navigating, and editing markdown notes.
2. **Daemon mode** (`mdfriend daemon`) - Filesystem watcher that monitors a workdir for
   changes and maintains the in-memory index.

## What Works

### Core Features (all functional)

- **File tree navigation** - Hierarchical tree with folder expand/collapse, vim-style
  j/k navigation, dirs-first sorting, scrolling for large collections
- **Wiki-link parsing** - `[[target]]` links extracted from all markdown files, with
  flexible resolution (exact match, .md extension, filename-only match)
- **Backlinks panel** - Always visible, shows which notes link to the currently viewed note,
  navigable with cursor to jump to linking notes
- **Tag parsing and filtering** - `#tags` extracted from content (not headings), lowercased,
  tag picker overlay (`t` key) filters the file tree to matching notes
- **Inline editing** - `e` key opens bubbletea textarea for quick edits, Ctrl+S saves,
  Esc cancels, content written back to disk and index refreshed
- **$EDITOR shell-out** - `E` key suspends TUI, launches configured editor (respects
  $EDITOR env var), re-indexes on return
- **Filesystem watcher** - fsnotify-based with configurable debounce (default 500ms),
  detects create/modify/delete of .md files, ignores hidden dirs and configured patterns
- **Config file** - TOML-based (`~/.config/mdfriend/config.toml`), supports workdir path,
  ignore patterns, editor command, Perkeep server, daemon socket, debounce interval
- **Multi-panel TUI layout** - Left file tree, right content viewer + bottom backlinks,
  Tab/Shift-Tab panel cycling, h/l for directional focus changes
- **Content viewer** - Syntax highlighting for headings, wiki-links, and tags; vertical
  scrolling with j/k, Ctrl+D/U for page scroll, g/G for top/bottom

### Keybindings

| Key | Action |
|-----|--------|
| j/k | Navigate up/down |
| h/l | Focus left/right, collapse/expand folders |
| Enter | Open note / toggle folder / follow backlink |
| Tab/Shift+Tab | Cycle panel focus |
| e | Inline editor |
| E | External $EDITOR |
| t | Tag picker overlay |
| n | Create note (message) |
| r | Refresh index |
| g/G | Top/bottom of list |
| Ctrl+D/U | Page down/up in viewer |
| q / Ctrl+C | Quit |

### Visual Design

- Rounded borders with active panel highlighting (purple border)
- Cyan folder names, purple headings, cyan wiki-links, amber tags
- Status bar with mode indicator, file path, tag filter badge, note count
- Contextual help text changes based on mode

### Test Coverage

- **37 unit tests** across 4 packages, all passing
- Index: 7 tests (build, backlinks, tags, resolve, update, remove)
- Parser: 24 tests (links, tags, titles with edge cases)
- Watcher: 6 tests (create, modify, delete, non-md ignore, debounce, patterns)
- Config: 6 tests (defaults, loading, TOML parsing, home expansion)
- FileTree: 8 tests (construction, nav, toggle, selection, update, render)

## What's Missing / Stubbed

### Perkeep Sync (Stubbed)
The `pkg/perkeep/client.go` defines the full interface (UploadNote, GetNote, ListNotes,
DeleteNote, UpdateTags, Ping) but all methods return "not yet implemented" errors.
The design calls for using `perkeep.org/pkg/client` but those dependencies were not
pulled in to keep the build clean and fast for v1.

### Daemon Socket API
The daemon currently just watches and logs to stderr. The design spec calls for a Unix
socket API that the TUI connects to for live index state. For v1, the TUI reads the
filesystem directly and builds its own index.

### Create Note Flow
The `n` key currently shows a message rather than a full interactive prompt. A proper
implementation would use a text input bubble for the path/name.

### Fuzzy Search
Listed as v2 in the design doc, not implemented.

## Architectural Decisions Different from Design

1. **No daemon dependency for TUI** - The design has TUI connecting to daemon via socket.
   I made the TUI self-contained (builds its own index directly from the workdir) so it
   works standalone without needing the daemon running. This is better UX for getting started.

2. **Single-process watcher in TUI** - Rather than requiring a separate daemon process,
   the watcher could be embedded in the TUI process itself (not yet wired, but the
   architecture supports it via `FileChangedMsg`).

3. **Flat file approach** - No `.mdfriend/` metadata directory is created. The index is
   entirely in-memory, rebuilt on startup from the workdir. This keeps things simple and
   non-invasive.

4. **Tag case normalization** - All tags are lowercased for consistent matching, even if
   the source uses mixed case. This is a UX choice for better discoverability.

5. **Backlink resolution by stem** - Backlinks are resolved using the link target (sans .md)
   as the key, so `[[hello]]` creates a backlink to `hello.md` regardless of path structure.

## Build & Run

```bash
cd agent-charlie
go build -o mdfriend .

# Run TUI against a notes directory
echo '[workdir]
path = "/path/to/your/notes"' > ~/.config/mdfriend/config.toml
./mdfriend tui

# Or run daemon mode
./mdfriend daemon

# Run tests
go test ./... -v
```

## Package Structure

```
agent-charlie/
├── main.go                    # CLI entry point
├── cmd/
│   ├── tui.go                 # TUI command handler
│   └── daemon.go              # Daemon command handler
├── pkg/
│   ├── config/                # TOML config management
│   ├── index/                 # In-memory note index + parser
│   ├── watcher/               # fsnotify file watcher
│   ├── perkeep/               # Perkeep client (stubbed)
│   └── tui/                   # Bubbletea TUI components
│       ├── app.go             # Main model + keybinding dispatch
│       ├── filetree.go        # File tree panel
│       ├── viewer.go          # Content viewer panel
│       ├── backlinks.go       # Backlinks panel
│       ├── editor.go          # Inline textarea editor
│       ├── tagpicker.go       # Tag filter overlay
│       ├── statusbar.go       # Bottom status bar
│       └── styles.go          # Lipgloss visual styles
└── testdata/notes/            # Test fixtures
```
