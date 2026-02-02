// ABOUTME: Client for connecting to the mdvault daemon over Unix socket.
// ABOUTME: Used by the TUI to query the daemon for notes, backlinks, and tags.
package daemon

import (
	"encoding/json"
	"fmt"
	"net"

	"github.com/harperreed/mdvault/internal/domain"
)

// Client connects to the daemon server over a Unix socket.
type Client struct {
	socketPath string
	conn       net.Conn
	encoder    *json.Encoder
	decoder    *json.Decoder
}

// NewClient creates a new daemon client.
func NewClient(socketPath string) *Client {
	return &Client{
		socketPath: socketPath,
	}
}

// Connect establishes a connection to the daemon.
func (c *Client) Connect() error {
	conn, err := net.Dial("unix", c.socketPath)
	if err != nil {
		return fmt.Errorf("connect to daemon: %w", err)
	}
	c.conn = conn
	c.encoder = json.NewEncoder(conn)
	c.decoder = json.NewDecoder(conn)
	return nil
}

// Close closes the connection to the daemon.
func (c *Client) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// NoteInfo is a lightweight note representation returned by list operations.
type NoteInfo struct {
	Path  string   `json:"path"`
	Title string   `json:"title"`
	Tags  []string `json:"tags"`
}

// ListNotes returns all notes from the daemon.
func (c *Client) ListNotes() ([]NoteInfo, error) {
	resp, err := c.call("list_notes", nil)
	if err != nil {
		return nil, err
	}

	var notes []NoteInfo
	if err := json.Unmarshal(resp, &notes); err != nil {
		return nil, fmt.Errorf("unmarshal notes: %w", err)
	}
	return notes, nil
}

// GetNote returns a full note by path.
func (c *Client) GetNote(path string) (*domain.Note, error) {
	params := map[string]string{"path": path}
	resp, err := c.call("get_note", params)
	if err != nil {
		return nil, err
	}

	var note domain.Note
	if err := json.Unmarshal(resp, &note); err != nil {
		return nil, fmt.Errorf("unmarshal note: %w", err)
	}
	return &note, nil
}

// GetBacklinks returns paths of notes linking to the given path.
func (c *Client) GetBacklinks(path string) ([]string, error) {
	params := map[string]string{"path": path}
	resp, err := c.call("get_backlinks", params)
	if err != nil {
		return nil, err
	}

	var backlinks []string
	if err := json.Unmarshal(resp, &backlinks); err != nil {
		return nil, fmt.Errorf("unmarshal backlinks: %w", err)
	}
	return backlinks, nil
}

// GetTags returns all tags from the index.
func (c *Client) GetTags() ([]string, error) {
	resp, err := c.call("get_tags", nil)
	if err != nil {
		return nil, err
	}

	var tags []string
	if err := json.Unmarshal(resp, &tags); err != nil {
		return nil, fmt.Errorf("unmarshal tags: %w", err)
	}
	return tags, nil
}

// SaveNote writes new content for a note.
func (c *Client) SaveNote(path string, content string) error {
	params := map[string]string{"path": path, "content": content}
	_, err := c.call("save_note", params)
	return err
}

// CreateNote creates a new note at the given path.
func (c *Client) CreateNote(path string) error {
	params := map[string]string{"path": path}
	_, err := c.call("create_note", params)
	return err
}

// GetFileTree returns the file tree structure.
func (c *Client) GetFileTree() (*domain.FileNode, error) {
	resp, err := c.call("file_tree", nil)
	if err != nil {
		return nil, err
	}

	var tree domain.FileNode
	if err := json.Unmarshal(resp, &tree); err != nil {
		return nil, fmt.Errorf("unmarshal tree: %w", err)
	}
	return &tree, nil
}

// call sends a request and returns the response result.
func (c *Client) call(method string, params interface{}) (json.RawMessage, error) {
	req := Request{Method: method}
	if params != nil {
		data, err := json.Marshal(params)
		if err != nil {
			return nil, err
		}
		req.Params = data
	}

	if err := c.encoder.Encode(req); err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}

	var resp Response
	if err := c.decoder.Decode(&resp); err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.Error != "" {
		return nil, fmt.Errorf("daemon error: %s", resp.Error)
	}

	data, err := json.Marshal(resp.Result)
	if err != nil {
		return nil, err
	}
	return data, nil
}
