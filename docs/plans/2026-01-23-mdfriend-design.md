# mdfriend Design

A TUI markdown manager and knowledge base backed by Perkeep.

## Summary

mdfriend is a Go CLI tool with two modes: a sync daemon that watches a local workdir of markdown files and syncs them to a Perkeep instance, and a bubbletea-based TUI for browsing, linking, and editing notes.

## Core Decisions

- **Language:** Go (native Perkeep client libraries + bubbletea TUI)
- **Storage:** Perkeep as source of truth, local workdir as cache
- **Data model:** One permanode per note, links/backlinks parsed client-side from markdown content
- **Editing:** Hybrid — inline textarea for quick edits, $EDITOR shell-out for serious writing
- **Organization:** Hierarchical folder structure in the workdir
- **Features (v1):** `[[wiki-links]]` with backlinks, `#tags` with filtering
- **Sync scope:** Markdown files are first-class; referenced assets (images, PDFs) are uploaded as associated blobs

## Architecture

Single binary: `mdfriend daemon` and `mdfriend tui`.

### Packages

- `pkg/perkeep` — Thin wrapper around Perkeep client libs. Permanode CRUD, blob uploads, attribute queries (title, tags, camliContent).
- `pkg/index` — In-memory index built from the workdir. Parses markdown for `[[wiki-links]]` and `#tags`, builds backlink graph, maintains file-to-permanode mapping.
- `pkg/watcher` — Filesystem watcher (fsnotify). Detects changes to `.md` files and referenced assets. Debounces rapid saves, queues sync operations.
- `pkg/sync` — Bidirectional sync logic. Local change: parse, update index, upload to Perkeep. Startup: pull remote changes newer than local cache. Conflict strategy: last-write-wins, losers go to `.mdfriend/conflicts/`.
- `cmd/daemon` — Long-running process wiring watcher + sync. Exposes Unix socket API for TUI to query index state.
- `cmd/tui` — Bubbletea app connecting to daemon socket. Renders file tree, backlinks panel, tag filter. Handles inline editing and $EDITOR shell-out.

### Data Flow

```
Filesystem → Watcher → Sync → Perkeep
                ↑                  |
                |    (on startup)  |
                +------ pull ------+
```

Watcher ignores self-triggered events from sync pulls.

### Config

`~/.config/mdfriend/config.toml`:

```toml
[perkeep]
server = "http://localhost:3179"

[workdir]
path = "~/notes"
ignore = ["*.tmp", ".DS_Store"]

[editor]
command = "$EDITOR"

[daemon]
socket = "/tmp/mdfriend.sock"
debounce_ms = 500
```

### Perkeep Schema

Each note is a permanode with:
- `title` claim — note title (derived from filename or first H1)
- `tag` claims — one per `#tag` found in content
- `camliContent` — points to the markdown blob
- `camliMember` — (optional) associated asset blobs for referenced files

### TUI Layout

```
┌─────────────────────────────────────────────────┐
│ [mdfriend] ~/notes                    [tags: #] │
├──────────────┬──────────────────────────────────┤
│ File Tree    │ Note Content / Editor            │
│              │                                  │
│ > folder/    │ # My Note                        │
│   note1.md   │                                  │
│   note2.md   │ Some content with [[link]]       │
│ > other/     │                                  │
│              ├──────────────────────────────────┤
│              │ Backlinks:                       │
│              │  - other/note3.md                │
│              │  - folder/note1.md               │
└──────────────┴──────────────────────────────────┘
```

### Key Interactions

1. **Navigate** — arrow keys / j/k in file tree, enter to open
2. **Follow link** — cursor on `[[link]]`, enter to jump
3. **Quick edit** — `e` for inline textarea, `E` for $EDITOR
4. **Create note** — `n`, prompted for path/name
5. **Tag filter** — `t` opens tag picker, filters tree
6. **Backlinks** — always visible in bottom panel for current note
7. **Search** — `/` for fuzzy find across titles and content (v2)

## Future (not v1)

- Fuzzy finder (Cmd+O style)
- Live markdown preview/render
- Graph visualization of links
- Multiple workdirs
- Server-side backlink queries via Perkeep claims
