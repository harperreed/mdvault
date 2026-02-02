// ABOUTME: HTTP-based Perkeep client that implements the Storage interface.
// ABOUTME: Communicates with a Perkeep server for permanode and blob operations.
package perkeep

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/harper/mdfriend/internal/domain"
)

// Client is an HTTP-based implementation of the Storage interface.
type Client struct {
	serverURL  string
	httpClient *http.Client
}

// NewClient creates a new Perkeep client connecting to the given server URL.
func NewClient(serverURL string) *Client {
	return &Client{
		serverURL: serverURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// signRequest is a placeholder for authentication (Perkeep uses various auth methods).
type signedJSON struct {
	CamliVersion int    `json:"camliVersion"`
	CamliType    string `json:"camliType"`
	CamliSigner  string `json:"camliSigner,omitempty"`
}

// PutNote creates or updates a note's permanode in Perkeep.
func (c *Client) PutNote(ctx context.Context, note *domain.Note) (string, error) {
	// If no permanode exists, create one
	permanodeRef := note.PermanodeRef
	if permanodeRef == "" {
		ref, err := c.createPermanode(ctx)
		if err != nil {
			return "", fmt.Errorf("create permanode: %w", err)
		}
		permanodeRef = ref
	}

	// Upload the content blob
	contentRef, err := c.uploadBlob(ctx, []byte(note.Content))
	if err != nil {
		return "", fmt.Errorf("upload content: %w", err)
	}

	// Set claims on the permanode
	claims := []claim{
		{Attr: "title", Value: note.Title},
		{Attr: "camliContent", Value: contentRef},
		{Attr: "mdfriend:path", Value: note.Path},
	}

	// Add tag claims
	for _, tag := range note.Tags {
		claims = append(claims, claim{Attr: "tag", Value: tag})
	}

	if err := c.setClaims(ctx, permanodeRef, claims); err != nil {
		return "", fmt.Errorf("set claims: %w", err)
	}

	return permanodeRef, nil
}

// GetNote retrieves a note by its permanode reference.
func (c *Client) GetNote(ctx context.Context, permanodeRef string) (*domain.Note, error) {
	// Describe the permanode to get its attributes
	attrs, err := c.describe(ctx, permanodeRef)
	if err != nil {
		return nil, fmt.Errorf("describe permanode: %w", err)
	}

	// Get the content blob
	contentRef, ok := attrs["camliContent"]
	if !ok {
		return nil, fmt.Errorf("permanode %s has no camliContent", permanodeRef)
	}

	content, err := c.GetBlobContent(ctx, contentRef)
	if err != nil {
		return nil, fmt.Errorf("get content blob: %w", err)
	}

	note := &domain.Note{
		Path:         attrs["mdfriend:path"],
		Title:        attrs["title"],
		Content:      string(content),
		PermanodeRef: permanodeRef,
	}

	// Parse tags from attributes
	if tagStr, ok := attrs["tag"]; ok && tagStr != "" {
		note.Tags = []string{tagStr}
	}

	return note, nil
}

// ListNotes returns all known notes from the storage.
func (c *Client) ListNotes(ctx context.Context) ([]*domain.Note, error) {
	// Search for permanodes with mdfriend:path attribute
	refs, err := c.searchByAttribute(ctx, "mdfriend:path")
	if err != nil {
		return nil, fmt.Errorf("search notes: %w", err)
	}

	var notes []*domain.Note
	for _, ref := range refs {
		note, err := c.GetNote(ctx, ref)
		if err != nil {
			continue // Skip notes that can't be retrieved
		}
		notes = append(notes, note)
	}

	return notes, nil
}

// DeleteNote removes a note's permanode from active use by setting a deletion claim.
func (c *Client) DeleteNote(ctx context.Context, permanodeRef string) error {
	return c.setDeleteClaim(ctx, permanodeRef)
}

// GetBlobContent retrieves the raw content of a blob by reference.
func (c *Client) GetBlobContent(ctx context.Context, blobRef string) ([]byte, error) {
	url := fmt.Sprintf("%s/camli/sha1-%s", c.serverURL, blobRef)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("blob fetch failed: %s", resp.Status)
	}

	return io.ReadAll(resp.Body)
}

// LastModified returns the last modification time of a permanode.
func (c *Client) LastModified(ctx context.Context, permanodeRef string) (time.Time, error) {
	attrs, err := c.describe(ctx, permanodeRef)
	if err != nil {
		return time.Time{}, err
	}

	modStr, ok := attrs["camliModTime"]
	if !ok {
		return time.Time{}, fmt.Errorf("no modification time for %s", permanodeRef)
	}

	return time.Parse(time.RFC3339, modStr)
}

// --- internal helpers ---

type claim struct {
	Attr  string
	Value string
}

func (c *Client) createPermanode(ctx context.Context) (string, error) {
	payload := map[string]interface{}{
		"camliVersion": 1,
		"camliType":    "permanode",
		"random":       fmt.Sprintf("%d", time.Now().UnixNano()),
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	return c.uploadBlob(ctx, data)
}

func (c *Client) uploadBlob(ctx context.Context, data []byte) (string, error) {
	url := fmt.Sprintf("%s/bs-and-maybe-also-determine-whether-it-was-published/camli/upload", c.serverURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/octet-stream")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("upload failed: %s", resp.Status)
	}

	var result struct {
		Received []struct {
			BlobRef string `json:"blobRef"`
		} `json:"received"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if len(result.Received) == 0 {
		return "", fmt.Errorf("no blobs received")
	}

	return result.Received[0].BlobRef, nil
}

func (c *Client) setClaims(ctx context.Context, permanodeRef string, claims []claim) error {
	for _, cl := range claims {
		payload := map[string]interface{}{
			"camliVersion": 1,
			"camliType":    "claim",
			"permaNode":    permanodeRef,
			"claimType":    "set-attribute",
			"attribute":    cl.Attr,
			"value":        cl.Value,
			"claimDate":    time.Now().UTC().Format(time.RFC3339),
		}

		data, err := json.Marshal(payload)
		if err != nil {
			return err
		}

		if _, err := c.uploadBlob(ctx, data); err != nil {
			return fmt.Errorf("set claim %s=%s: %w", cl.Attr, cl.Value, err)
		}
	}
	return nil
}

func (c *Client) setDeleteClaim(ctx context.Context, permanodeRef string) error {
	payload := map[string]interface{}{
		"camliVersion": 1,
		"camliType":    "claim",
		"permaNode":    permanodeRef,
		"claimType":    "delete",
		"claimDate":    time.Now().UTC().Format(time.RFC3339),
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	_, err = c.uploadBlob(ctx, data)
	return err
}

func (c *Client) describe(ctx context.Context, ref string) (map[string]string, error) {
	url := fmt.Sprintf("%s/ui/describe?blobref=%s", c.serverURL, ref)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("describe failed: %s", resp.Status)
	}

	var result struct {
		Meta map[string]struct {
			PermanodeAttrs map[string][]string `json:"permanodeAttrs"`
		} `json:"meta"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	attrs := make(map[string]string)
	if meta, ok := result.Meta[ref]; ok {
		for key, vals := range meta.PermanodeAttrs {
			if len(vals) > 0 {
				attrs[key] = vals[0]
			}
		}
	}

	return attrs, nil
}

func (c *Client) searchByAttribute(ctx context.Context, attr string) ([]string, error) {
	url := fmt.Sprintf("%s/camli/search/query", c.serverURL)

	query := map[string]interface{}{
		"constraint": map[string]interface{}{
			"permanode": map[string]interface{}{
				"attr": attr,
			},
		},
	}

	data, err := json.Marshal(query)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("search failed: %s", resp.Status)
	}

	var result struct {
		Blobs []struct {
			Blob string `json:"blob"`
		} `json:"blobs"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	refs := make([]string, 0, len(result.Blobs))
	for _, b := range result.Blobs {
		refs = append(refs, b.Blob)
	}

	return refs, nil
}
