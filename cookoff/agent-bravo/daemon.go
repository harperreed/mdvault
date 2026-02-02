// ABOUTME: Daemon mode wiring watcher + sync + a Unix socket API for TUI
// ABOUTME: communication. Handles file events and serves index queries.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/fsnotify/fsnotify"
)

// Daemon is the long-running sync process
type Daemon struct {
	cfg     Config
	idx     *Index
	watcher *Watcher
	syncer  *Syncer
	pk      *PerkeepClient
	socket  net.Listener
}

// SocketRequest is a JSON request from the TUI to the daemon
type SocketRequest struct {
	Action string `json:"action"`
	Path   string `json:"path,omitempty"`
	Tag    string `json:"tag,omitempty"`
}

// SocketResponse is a JSON response from the daemon to the TUI
type SocketResponse struct {
	OK        bool     `json:"ok"`
	Error     string   `json:"error,omitempty"`
	Notes     []*Note  `json:"notes,omitempty"`
	Tags      []string `json:"tags,omitempty"`
	Backlinks []string `json:"backlinks,omitempty"`
}

func NewDaemon(cfg Config) *Daemon {
	pk := NewPerkeepClient(cfg.Perkeep.Server)
	idx := NewIndex(cfg.Workdir.Path)
	syncer := NewSyncer(idx, pk, cfg.Workdir.Path)
	watcher := NewWatcher(cfg.Workdir.Path, cfg.Daemon.DebounceMs, cfg.Workdir.Ignore)

	return &Daemon{
		cfg:     cfg,
		idx:     idx,
		watcher: watcher,
		syncer:  syncer,
		pk:      pk,
	}
}

// Run starts the daemon (blocking)
func (d *Daemon) Run() error {
	// Build initial index
	log.Printf("building index from %s", d.cfg.Workdir.Path)
	if err := d.idx.BuildFromDisk(); err != nil {
		return fmt.Errorf("build index: %w", err)
	}
	log.Printf("indexed %d notes", len(d.idx.AllNotes()))

	// Start watcher
	if err := d.watcher.Start(); err != nil {
		return fmt.Errorf("start watcher: %w", err)
	}
	defer d.watcher.Stop()

	// Start socket server
	if err := d.startSocket(); err != nil {
		return fmt.Errorf("start socket: %w", err)
	}
	defer d.stopSocket()

	// Try to ping Perkeep (non-fatal if unavailable)
	if err := d.pk.Ping(); err != nil {
		log.Printf("warning: perkeep not reachable: %v (will retry on sync)", err)
	} else {
		log.Printf("perkeep connected at %s", d.cfg.Perkeep.Server)
	}

	// Handle signals
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	log.Printf("daemon running, socket at %s", d.cfg.Daemon.Socket)

	// Main event loop
	for {
		select {
		case event := <-d.watcher.Events():
			d.handleFileEvent(event)

		case sig := <-sigCh:
			log.Printf("received %s, shutting down", sig)
			return nil
		}
	}
}

func (d *Daemon) handleFileEvent(event WatchEvent) {
	log.Printf("file event: %s (%s)", event.RelPath, event.Op)

	if event.Op.Has(fsnotify.Remove) || event.Op.Has(fsnotify.Rename) {
		d.syncer.HandleDelete(event.RelPath)
		return
	}

	// Update index
	if err := d.idx.UpdateNote(event.RelPath); err != nil {
		log.Printf("index update error: %v", err)
		return
	}

	// Sync to Perkeep (best-effort)
	if err := d.syncer.SyncNote(event.RelPath); err != nil {
		log.Printf("sync error: %v", err)
	}
}

func (d *Daemon) startSocket() error {
	// Remove existing socket
	os.Remove(d.cfg.Daemon.Socket)

	ln, err := net.Listen("unix", d.cfg.Daemon.Socket)
	if err != nil {
		return err
	}
	d.socket = ln

	go d.acceptConnections()
	return nil
}

func (d *Daemon) stopSocket() {
	if d.socket != nil {
		d.socket.Close()
		os.Remove(d.cfg.Daemon.Socket)
	}
}

func (d *Daemon) acceptConnections() {
	for {
		conn, err := d.socket.Accept()
		if err != nil {
			return // socket closed
		}
		go d.handleConnection(conn)
	}
}

func (d *Daemon) handleConnection(conn net.Conn) {
	defer conn.Close()

	decoder := json.NewDecoder(conn)
	encoder := json.NewEncoder(conn)

	var req SocketRequest
	if err := decoder.Decode(&req); err != nil {
		encoder.Encode(SocketResponse{Error: err.Error()})
		return
	}

	resp := d.handleRequest(req)
	encoder.Encode(resp)
}

func (d *Daemon) handleRequest(req SocketRequest) SocketResponse {
	switch req.Action {
	case "list":
		return SocketResponse{OK: true, Notes: d.idx.AllNotes()}

	case "tags":
		return SocketResponse{OK: true, Tags: d.idx.AllTags()}

	case "backlinks":
		bl := d.idx.GetBacklinks(req.Path)
		return SocketResponse{OK: true, Backlinks: bl}

	case "notes_by_tag":
		notes := d.idx.NotesWithTag(req.Tag)
		return SocketResponse{OK: true, Notes: notes}

	case "sync":
		if err := d.syncer.SyncAll(); err != nil {
			return SocketResponse{Error: err.Error()}
		}
		return SocketResponse{OK: true}

	default:
		return SocketResponse{Error: fmt.Sprintf("unknown action: %s", req.Action)}
	}
}
