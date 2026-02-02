# Agent Bravo Implementation Plan

## Philosophy: Pragmatic Speed

Fewer files, less ceremony, more working code. Inline where sensible.
Ship a working v1, then refine.

## Structure (flat-ish)

```
.
├── main.go           — entrypoint, CLI dispatch (daemon vs tui)
├── config.go         — config loading (TOML)
├── index.go          — in-memory index: wiki-links, tags, backlinks
├── watcher.go        — fsnotify watcher with debounce
├── perkeep.go        — perkeep client wrapper (permanode CRUD)
├── sync.go           — sync logic (local→perkeep, perkeep→local on startup)
├── daemon.go         — daemon mode: watcher + sync + unix socket API
├── tui.go            — bubbletea TUI: file tree, content, backlinks
├── tui_model.go      — TUI model/state
├── tui_keys.go       — keybindings
├── editor.go         — inline edit + $EDITOR shell-out
├── *_test.go         — tests for each component
├── go.mod / go.sum
├── config.toml.example
├── PLAN.md
└── RESULTS.md
```

## Implementation Order

1. `go mod init` + dependencies
2. `config.go` — load config from file or defaults
3. `index.go` — parse markdown for [[links]] and #tags, build backlinks
4. `index_test.go` — unit tests for parsing
5. `watcher.go` — fsnotify with debounce
6. `perkeep.go` — perkeep client (permanode create/update, blob upload, search)
7. `sync.go` — sync orchestration
8. `daemon.go` — wire watcher+sync, unix socket for TUI communication
9. `tui_model.go` — TUI state
10. `tui.go` — bubbletea rendering (file tree + content + backlinks)
11. `tui_keys.go` — keybindings
12. `editor.go` — inline edit + $EDITOR
13. `main.go` — CLI entrypoint
14. Integration test / smoke test
15. RESULTS.md

## Key Decisions (diverging from design)

- **No separate `pkg/` directories** — flat package, one binary, less indirection
- **Unix socket API is simple JSON-over-newline** — no gRPC, no protobuf
- **Daemon and TUI in same process initially** — TUI starts daemon goroutine if not already running
- **Perkeep integration uses HTTP client directly** — avoids importing heavy perkeep client libs that may have version issues; uses the Perkeep HTTP API (search, upload, claim)
- **Config defaults are sane** — works without config file for local dev

## v1 Scope

- [x] Daemon watches workdir, syncs to Perkeep
- [x] TUI shows file tree with folder expansion
- [x] Wiki-link parsing + backlink display
- [x] Tag parsing + tag filter in TUI
- [x] Inline edit (textarea) + $EDITOR shell-out
- [x] Create new note
- [ ] Bidirectional sync (pull on startup) — stretch goal
- [ ] Conflict resolution — stretch goal
