// ABOUTME: HTTP-based Perkeep client that implements the Storage interface.
// ABOUTME: Communicates directly with Perkeep's REST API for permanode and blob operations.
package perkeep

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"time"

	"github.com/harper/mdfriend/internal/domain"
)

// Client is an HTTP-based implementation of the Storage interface.
type Client struct {
	serverURL  string
	authToken  string
	httpClient *http.Client

	// Discovered from server config endpoint
	blobRoot    string
	searchRoot  string
	signHandler string
	signerRef   string
}

// NewClient creates a new Perkeep client connecting to the given server URL.
func NewClient(serverURL, authToken string) *Client {
	return &Client{
		serverURL: serverURL,
		authToken: authToken,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Discover queries the server config endpoint to learn the correct API paths.
func (c *Client) Discover(ctx context.Context) error {
	url := c.serverURL + "/ui/?camli.mode=config"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	c.setAuth(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("discover config: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("discover config: status %s", resp.Status)
	}

	var config struct {
		BlobRoot    string `json:"blobRoot"`
		SearchRoot  string `json:"searchRoot"`
		SignHandler string `json:"signHandler"`
		Signing     struct {
			PublicKeyBlobRef string `json:"publicKeyBlobRef"`
		} `json:"signing"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&config); err != nil {
		return fmt.Errorf("parse config: %w", err)
	}

	c.blobRoot = config.BlobRoot
	c.searchRoot = config.SearchRoot
	c.signHandler = config.SignHandler
	c.signerRef = config.Signing.PublicKeyBlobRef

	if c.blobRoot == "" || c.searchRoot == "" {
		return fmt.Errorf("incomplete server config: blobRoot=%q searchRoot=%q", c.blobRoot, c.searchRoot)
	}

	return nil
}

// PutNote creates or updates a note's permanode in Perkeep.
func (c *Client) PutNote(ctx context.Context, note *domain.Note) (string, error) {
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

	// Set claims on the permanode (non-tag attributes use set-attribute)
	claims := []claim{
		{Attr: "title", Value: note.Title},
		{Attr: "camliContent", Value: contentRef},
		{Attr: "mdfriend:path", Value: note.Path},
	}

	if err := c.setClaims(ctx, permanodeRef, claims); err != nil {
		return "", fmt.Errorf("set claims: %w", err)
	}

	// Clear existing tags with del-attribute, then add-attribute for each tag
	if err := c.setClaimSigned(ctx, permanodeRef, "del-attribute", "tag", ""); err != nil {
		return "", fmt.Errorf("del tags: %w", err)
	}
	for _, tag := range note.Tags {
		if err := c.setClaimSigned(ctx, permanodeRef, "add-attribute", "tag", tag); err != nil {
			return "", fmt.Errorf("add tag %s: %w", tag, err)
		}
	}

	return permanodeRef, nil
}

// GetNote retrieves a note by its permanode reference.
func (c *Client) GetNote(ctx context.Context, permanodeRef string) (*domain.Note, error) {
	attrs, allAttrs, err := c.describe(ctx, permanodeRef)
	if err != nil {
		return nil, fmt.Errorf("describe permanode: %w", err)
	}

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

	// Parse multi-valued tags
	if tags, ok := allAttrs["tag"]; ok {
		note.Tags = tags
	}

	return note, nil
}

// ListNotes returns all known notes from the storage.
func (c *Client) ListNotes(ctx context.Context) ([]*domain.Note, error) {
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
	return c.setClaimSigned(ctx, permanodeRef, "delete", "", "")
}

// GetBlobContent retrieves the raw content of a blob by reference.
func (c *Client) GetBlobContent(ctx context.Context, blobRef string) ([]byte, error) {
	url := fmt.Sprintf("%s%scamli/%s", c.serverURL, c.blobRoot, blobRef)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	c.setAuth(req)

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
	attrs, _, err := c.describe(ctx, permanodeRef)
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

func (c *Client) setAuth(req *http.Request) {
	if c.authToken != "" {
		req.Header.Set("Authorization", "Token "+c.authToken)
	}
}

func (c *Client) createPermanode(ctx context.Context) (string, error) {
	schema := map[string]interface{}{
		"camliVersion": 1,
		"camliType":    "permanode",
		"camliSigner":  c.signerRef,
		"random":       fmt.Sprintf("%d", time.Now().UnixNano()),
	}

	data, err := json.Marshal(schema)
	if err != nil {
		return "", err
	}

	signed, err := c.signBlob(ctx, data)
	if err != nil {
		return "", fmt.Errorf("sign permanode: %w", err)
	}

	return c.uploadBlob(ctx, signed)
}

func (c *Client) uploadBlob(ctx context.Context, data []byte) (string, error) {
	// Perkeep requires multipart form with field name = sha1 hash of content
	h := sha1.New()
	h.Write(data)
	blobRef := fmt.Sprintf("sha1-%x", h.Sum(nil))

	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	part, err := w.CreateFormFile(blobRef, blobRef)
	if err != nil {
		return "", err
	}
	if _, err := part.Write(data); err != nil {
		return "", err
	}
	w.Close()

	url := fmt.Sprintf("%s%scamli/upload", c.serverURL, c.blobRoot)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	c.setAuth(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("upload failed (%s): %s", resp.Status, string(respBody))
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

func (c *Client) signBlob(ctx context.Context, unsigned []byte) ([]byte, error) {
	url := c.serverURL + c.signHandler
	formData := "json=" + string(unsigned)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader([]byte(formData)))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	c.setAuth(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("sign failed (%s): %s", resp.Status, string(body))
	}

	return body, nil
}

func (c *Client) setClaims(ctx context.Context, permanodeRef string, claims []claim) error {
	for _, cl := range claims {
		if err := c.setClaimSigned(ctx, permanodeRef, "set-attribute", cl.Attr, cl.Value); err != nil {
			return fmt.Errorf("set claim %s=%s: %w", cl.Attr, cl.Value, err)
		}
	}
	return nil
}

func (c *Client) setClaimSigned(ctx context.Context, permanodeRef, claimType, attr, value string) error {
	payload := map[string]interface{}{
		"camliVersion": 1,
		"camliType":    "claim",
		"camliSigner":  c.signerRef,
		"permaNode":    permanodeRef,
		"claimType":    claimType,
		"claimDate":    time.Now().UTC().Format(time.RFC3339),
	}

	if attr != "" {
		payload["attribute"] = attr
	}
	if value != "" {
		payload["value"] = value
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	signed, err := c.signBlob(ctx, data)
	if err != nil {
		return fmt.Errorf("sign claim: %w", err)
	}

	_, err = c.uploadBlob(ctx, signed)
	return err
}

func (c *Client) describe(ctx context.Context, ref string) (map[string]string, map[string][]string, error) {
	url := fmt.Sprintf("%s%scamli/search/describe?blobref=%s", c.serverURL, c.searchRoot, ref)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}
	c.setAuth(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("describe failed: %s", resp.Status)
	}

	var result struct {
		Meta map[string]struct {
			Permanode struct {
				Attr map[string][]string `json:"attr"`
			} `json:"permanode"`
		} `json:"meta"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, nil, err
	}

	attrs := make(map[string]string)
	var allAttrs map[string][]string
	if meta, ok := result.Meta[ref]; ok {
		allAttrs = meta.Permanode.Attr
		for key, vals := range allAttrs {
			if len(vals) > 0 {
				attrs[key] = vals[0]
			}
		}
	}

	return attrs, allAttrs, nil
}

func (c *Client) searchByAttribute(ctx context.Context, attr string) ([]string, error) {
	url := fmt.Sprintf("%s%scamli/search/query", c.serverURL, c.searchRoot)

	query := map[string]interface{}{
		"constraint": map[string]interface{}{
			"permanode": map[string]interface{}{
				"attr": attr,
				"numValue": map[string]interface{}{
					"min": 1,
				},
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
	c.setAuth(req)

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
