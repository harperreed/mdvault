// ABOUTME: Perkeep client wrapper providing permanode CRUD operations, blob uploads,
// ABOUTME: and attribute queries for syncing markdown notes to a Perkeep server.
package perkeep

import (
	"fmt"
)

// Client provides operations against a Perkeep server.
type Client struct {
	server string
}

// NoteRef holds the Perkeep reference for a synced note.
type NoteRef struct {
	Permanode string
	BlobRef   string
	Title     string
	Tags      []string
}

// NewClient creates a new Perkeep client for the given server URL.
func NewClient(server string) *Client {
	return &Client{
		server: server,
	}
}

// Server returns the configured server URL.
func (c *Client) Server() string {
	return c.server
}

// UploadNote creates or updates a permanode for the given note content.
// Returns the permanode and blob references.
func (c *Client) UploadNote(title string, content []byte, tags []string) (*NoteRef, error) {
	// TODO: Implement using perkeep.org/pkg/client
	// For v1, this is a stub that demonstrates the interface.
	return nil, fmt.Errorf("perkeep sync not yet implemented: server=%s", c.server)
}

// GetNote retrieves note content by permanode reference.
func (c *Client) GetNote(permanode string) ([]byte, error) {
	// TODO: Implement using perkeep.org/pkg/client
	return nil, fmt.Errorf("perkeep sync not yet implemented: server=%s", c.server)
}

// ListNotes returns all note permanodes known to the server.
func (c *Client) ListNotes() ([]*NoteRef, error) {
	// TODO: Implement using perkeep.org/pkg/search
	return nil, fmt.Errorf("perkeep sync not yet implemented: server=%s", c.server)
}

// DeleteNote removes a permanode (marks as deleted via claims).
func (c *Client) DeleteNote(permanode string) error {
	// TODO: Implement
	return fmt.Errorf("perkeep sync not yet implemented: server=%s", c.server)
}

// UpdateTags updates the tag claims on a permanode.
func (c *Client) UpdateTags(permanode string, tags []string) error {
	// TODO: Implement
	return fmt.Errorf("perkeep sync not yet implemented: server=%s", c.server)
}

// Ping checks connectivity to the Perkeep server.
func (c *Client) Ping() error {
	// TODO: Implement actual health check
	return fmt.Errorf("perkeep sync not yet implemented: server=%s", c.server)
}
