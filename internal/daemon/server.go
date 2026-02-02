// ABOUTME: Unix socket server that exposes the index state to the TUI.
// ABOUTME: Handles JSON-RPC-like requests for listing notes, backlinks, tags, and saving.
package daemon

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sync"

	"github.com/harperreed/mdvault/internal/domain"
	"github.com/harperreed/mdvault/internal/index"
	"github.com/harperreed/mdvault/internal/parser"
	syncpkg "github.com/harperreed/mdvault/internal/sync"
	"github.com/harperreed/mdvault/internal/watcher"
)

// Server is the daemon that wires together the watcher, sync engine, and index.
type Server struct {
	socketPath string
	workdir    string
	index      *index.Index
	syncEngine *syncpkg.Engine
	watcher    *watcher.Watcher
	listener   net.Listener
	cancel     context.CancelFunc
	wg         sync.WaitGroup
}

// NewServer creates a new daemon Server.
func NewServer(socketPath, workdir string, idx *index.Index, syncEngine *syncpkg.Engine, w *watcher.Watcher) *Server {
	return &Server{
		socketPath: socketPath,
		workdir:    workdir,
		index:      idx,
		syncEngine: syncEngine,
		watcher:    w,
	}
}

// Start begins the daemon: starts watching, syncing, and listening for TUI connections.
func (s *Server) Start(ctx context.Context) error {
	ctx, s.cancel = context.WithCancel(ctx)

	// Start the filesystem watcher
	if err := s.watcher.Start(ctx); err != nil {
		return fmt.Errorf("start watcher: %w", err)
	}

	// Start processing watch events
	s.wg.Add(1)
	go s.processEvents(ctx)

	// Start listening on the socket
	if err := s.listen(); err != nil {
		return fmt.Errorf("listen: %w", err)
	}

	// Accept connections
	s.wg.Add(1)
	go s.acceptLoop(ctx)

	return nil
}

// Stop gracefully shuts down the daemon.
func (s *Server) Stop() error {
	if s.cancel != nil {
		s.cancel()
	}
	if s.watcher != nil {
		s.watcher.Stop()
	}
	if s.listener != nil {
		s.listener.Close()
	}
	s.wg.Wait()

	// Clean up socket file
	os.Remove(s.socketPath)
	return nil
}

// processEvents reads watch events and feeds them to the sync engine.
func (s *Server) processEvents(ctx context.Context) {
	defer s.wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-s.watcher.Events():
			if !ok {
				return
			}
			// Process the event through the sync engine
			if err := s.syncEngine.HandleEvent(ctx, event); err != nil {
				// Log error in production
				_ = err
			}
		}
	}
}

// listen creates the Unix socket listener.
func (s *Server) listen() error {
	// Remove stale socket
	os.Remove(s.socketPath)

	// Ensure socket directory exists
	dir := filepath.Dir(s.socketPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	var err error
	s.listener, err = net.Listen("unix", s.socketPath)
	return err
}

// acceptLoop accepts and handles connections.
func (s *Server) acceptLoop(ctx context.Context) {
	defer s.wg.Done()

	for {
		conn, err := s.listener.Accept()
		if err != nil {
			select {
			case <-ctx.Done():
				return
			default:
				continue
			}
		}

		s.wg.Add(1)
		go s.handleConnection(ctx, conn)
	}
}

// Request represents a JSON request from the TUI.
type Request struct {
	Method string          `json:"method"`
	Params json.RawMessage `json:"params,omitempty"`
}

// Response represents a JSON response to the TUI.
type Response struct {
	Result interface{} `json:"result,omitempty"`
	Error  string      `json:"error,omitempty"`
}

// handleConnection processes a single TUI connection.
func (s *Server) handleConnection(ctx context.Context, conn net.Conn) {
	defer s.wg.Done()
	defer conn.Close()

	decoder := json.NewDecoder(conn)
	encoder := json.NewEncoder(conn)

	for {
		var req Request
		if err := decoder.Decode(&req); err != nil {
			return
		}

		resp := s.dispatch(ctx, req)
		if err := encoder.Encode(resp); err != nil {
			return
		}
	}
}

// dispatch routes a request to the appropriate handler.
func (s *Server) dispatch(ctx context.Context, req Request) Response {
	switch req.Method {
	case "list_notes":
		return s.handleListNotes()
	case "get_note":
		return s.handleGetNote(req.Params)
	case "get_backlinks":
		return s.handleGetBacklinks(req.Params)
	case "get_tags":
		return s.handleGetTags()
	case "save_note":
		return s.handleSaveNote(ctx, req.Params)
	case "create_note":
		return s.handleCreateNote(ctx, req.Params)
	case "file_tree":
		return s.handleFileTree()
	default:
		return Response{Error: fmt.Sprintf("unknown method: %s", req.Method)}
	}
}

func (s *Server) handleListNotes() Response {
	notes := s.index.ListAll()
	type noteInfo struct {
		Path  string   `json:"path"`
		Title string   `json:"title"`
		Tags  []string `json:"tags"`
	}

	result := make([]noteInfo, len(notes))
	for i, n := range notes {
		result[i] = noteInfo{
			Path:  n.Path,
			Title: n.Title,
			Tags:  n.Tags,
		}
	}
	return Response{Result: result}
}

func (s *Server) handleGetNote(params json.RawMessage) Response {
	var p struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return Response{Error: "invalid params"}
	}

	note, ok := s.index.Get(p.Path)
	if !ok {
		return Response{Error: fmt.Sprintf("note not found: %s", p.Path)}
	}
	return Response{Result: note}
}

func (s *Server) handleGetBacklinks(params json.RawMessage) Response {
	var p struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return Response{Error: "invalid params"}
	}

	backlinks := s.index.BacklinksFor(p.Path)
	return Response{Result: backlinks}
}

func (s *Server) handleGetTags() Response {
	tags := s.index.AllTags()
	return Response{Result: tags}
}

func (s *Server) handleSaveNote(ctx context.Context, params json.RawMessage) Response {
	var p struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return Response{Error: "invalid params"}
	}

	absPath := filepath.Join(s.workdir, p.Path)

	// Suppress watcher events to avoid double-sync
	s.watcher.Suppress(p.Path)

	if err := os.WriteFile(absPath, []byte(p.Content), 0644); err != nil {
		s.watcher.Unsuppress(p.Path)
		return Response{Error: fmt.Sprintf("write failed: %v", err)}
	}

	// Stat the file to get the actual ModTime after writing
	info, err := os.Stat(absPath)
	if err != nil {
		s.watcher.Unsuppress(p.Path)
		return Response{Error: fmt.Sprintf("stat failed: %v", err)}
	}

	// Update index directly with correct ModTime
	note := parser.NoteFromFile(p.Path, p.Content)
	note.ModTime = info.ModTime()
	s.index.Add(note)

	// Sync to perkeep
	event := domain.WatchEvent{Path: p.Path, Op: domain.OpModify}
	if err := s.syncEngine.HandleEvent(ctx, event); err != nil {
		s.watcher.Unsuppress(p.Path)
		return Response{Error: fmt.Sprintf("sync failed: %v", err)}
	}

	s.watcher.Unsuppress(p.Path)
	return Response{Result: "ok"}
}

func (s *Server) handleCreateNote(ctx context.Context, params json.RawMessage) Response {
	var p struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return Response{Error: "invalid params"}
	}

	absPath := filepath.Join(s.workdir, p.Path)

	// Create parent directory if needed
	dir := filepath.Dir(absPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return Response{Error: fmt.Sprintf("mkdir failed: %v", err)}
	}

	// Create empty note with title from filename
	title := p.Path[:len(p.Path)-len(filepath.Ext(p.Path))]
	title = filepath.Base(title)
	content := fmt.Sprintf("# %s\n\n", title)

	// Suppress watcher events to avoid double-sync
	s.watcher.Suppress(p.Path)

	if err := os.WriteFile(absPath, []byte(content), 0644); err != nil {
		s.watcher.Unsuppress(p.Path)
		return Response{Error: fmt.Sprintf("write failed: %v", err)}
	}

	// Stat the file to get actual ModTime
	info, err := os.Stat(absPath)
	if err != nil {
		s.watcher.Unsuppress(p.Path)
		return Response{Error: fmt.Sprintf("stat failed: %v", err)}
	}

	note := parser.NoteFromFile(p.Path, content)
	note.ModTime = info.ModTime()
	s.index.Add(note)

	// Sync to perkeep
	event := domain.WatchEvent{Path: p.Path, Op: domain.OpCreate}
	if err := s.syncEngine.HandleEvent(ctx, event); err != nil {
		s.watcher.Unsuppress(p.Path)
		return Response{Error: fmt.Sprintf("sync failed: %v", err)}
	}

	s.watcher.Unsuppress(p.Path)
	return Response{Result: "ok"}
}

func (s *Server) handleFileTree() Response {
	tree := s.index.FileTree()
	return Response{Result: tree}
}
