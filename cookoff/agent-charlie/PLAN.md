# Agent Charlie's Implementation Plan: TUI-First mdfriend

## Philosophy

Build the TUI experience first, make it feel polished and responsive, then wire
up the backend (index, watcher, perkeep sync). The user should feel delight when
navigating their notes before we worry about sync correctness.

## Phase 1: Project Skeleton + TUI Shell

1. Initialize Go module, add dependencies (bubbletea, lipgloss, bubbles, fsnotify)
2. Build the main TUI layout:
   - Left panel: file tree (collapsible folders, vim-style nav)
   - Right panel: note content viewer (rendered markdown)
   - Bottom panel: backlinks list
   - Status bar with mode indicator + tag filter display
3. Keybindings: j/k nav, enter to open, q to quit, h/l for panel focus

## Phase 2: Index + Markdown Parsing

4. Build the in-memory index:
   - Walk workdir, parse all .md files
   - Extract `[[wiki-links]]` with regex
   - Extract `#tags` with regex
   - Build forward-link and backlink graphs
5. Wire index data into TUI (real file tree, real content, real backlinks)

## Phase 3: Editing

6. Inline edit mode (`e` key) - textarea component for quick edits
7. External editor shell-out (`E` key) - suspend TUI, launch $EDITOR
8. Create note (`n` key) - prompt for path, create file, refresh index

## Phase 4: Tag Filtering

9. Tag picker overlay (`t` key) - list all known tags
10. Filter file tree to show only notes with selected tag
11. Clear filter with `Esc` or `t` again

## Phase 5: Filesystem Watcher

12. fsnotify watcher for the workdir
13. Debounce rapid changes (500ms default)
14. Re-index on file changes, update TUI reactively

## Phase 6: Perkeep Sync

15. Perkeep client wrapper (permanode CRUD, blob upload)
16. Sync on file change: update permanode claims
17. Startup sync: pull remote changes

## Phase 7: Daemon Mode

18. Unix socket server for daemon
19. daemon command: watcher + sync loop
20. TUI connects to daemon socket for index state

## Phase 8: Config + Polish

21. TOML config file parsing
22. CLI commands (daemon, tui)
23. Error handling, logging, graceful shutdown

## File Structure

```
agent-charlie/
├── PLAN.md
├── RESULTS.md
├── go.mod
├── go.sum
├── main.go
├── cmd/
│   ├── daemon.go
│   └── tui.go
├── pkg/
│   ├── config/
│   │   └── config.go
│   ├── index/
│   │   ├── index.go
│   │   ├── parser.go
│   │   └── index_test.go
│   ├── watcher/
│   │   ├── watcher.go
│   │   └── watcher_test.go
│   ├── perkeep/
│   │   └── client.go
│   └── tui/
│       ├── app.go
│       ├── filetree.go
│       ├── viewer.go
│       ├── backlinks.go
│       ├── statusbar.go
│       ├── editor.go
│       ├── tagpicker.go
│       └── styles.go
└── testdata/
    └── notes/
        ├── hello.md
        ├── folder/
        │   └── nested.md
        └── links.md
```

## Priority for v1

The MUST-HAVEs for a working v1:
- Compiles and runs
- TUI with file tree, content view, backlinks panel
- Wiki-link parsing + backlink resolution
- Tag parsing + tag filter
- Inline edit + $EDITOR shell-out
- Filesystem watcher with debounce
- Config file support
- Unit tests for index/parser

NICE-TO-HAVES if time allows:
- Perkeep sync (stubbed interface at minimum)
- Daemon mode with socket
- Create note flow
