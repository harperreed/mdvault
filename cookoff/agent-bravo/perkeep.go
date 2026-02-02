// ABOUTME: Perkeep client wrapper. Handles permanode CRUD, blob uploads, and
// ABOUTME: search queries via the Perkeep HTTP API.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
)

// PerkeepClient handles communication with a Perkeep server
type PerkeepClient struct {
	server string
	client *http.Client
}

// SearchResult represents a permanode from a Perkeep search
type SearchResult struct {
	BlobRef string
	Attrs   map[string][]string
}

func NewPerkeepClient(server string) *PerkeepClient {
	return &PerkeepClient{
		server: strings.TrimRight(server, "/"),
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// CreatePermanode creates a new permanode and returns its blobref
func (pc *PerkeepClient) CreatePermanode() (string, error) {
	// Perkeep creates permanodes via a signed JSON claim
	// For simplicity, we use the UI endpoint
	url := pc.server + "/sighelper/camli/sig/sign-and-upload"

	claim := map[string]interface{}{
		"camliVersion": 1,
		"camliType":    "permanode",
		"random":       fmt.Sprintf("%d", time.Now().UnixNano()),
	}
	claimJSON, _ := json.Marshal(claim)

	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	part, err := w.CreateFormField("json")
	if err != nil {
		return "", err
	}
	part.Write(claimJSON)
	w.Close()

	resp, err := pc.client.Post(url, w.FormDataContentType(), &body)
	if err != nil {
		return "", fmt.Errorf("create permanode: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("create permanode: status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var result struct {
		BlobRef string `json:"blobref"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode permanode response: %w", err)
	}

	return result.BlobRef, nil
}

// UploadBlob uploads a byte blob and returns its blobref
func (pc *PerkeepClient) UploadBlob(data []byte) (string, error) {
	url := pc.server + "/bs-and-maybe-also-index/camli/upload"

	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	part, err := w.CreateFormFile("blob", "blob")
	if err != nil {
		return "", err
	}
	part.Write(data)
	w.Close()

	resp, err := pc.client.Post(url, w.FormDataContentType(), &body)
	if err != nil {
		return "", fmt.Errorf("upload blob: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("upload blob: status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var result struct {
		Received []struct {
			BlobRef string `json:"blobRef"`
		} `json:"received"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode upload response: %w", err)
	}

	if len(result.Received) == 0 {
		return "", fmt.Errorf("upload blob: no blobrefs received")
	}

	return result.Received[0].BlobRef, nil
}

// SetAttribute sets a claim attribute on a permanode
func (pc *PerkeepClient) SetAttribute(permanode, attr, value string) error {
	url := pc.server + "/sighelper/camli/sig/sign-and-upload"

	claim := map[string]interface{}{
		"camliVersion": 1,
		"camliType":    "claim",
		"claimType":    "set-attribute",
		"permaNode":    permanode,
		"attribute":    attr,
		"value":        value,
		"claimDate":    time.Now().UTC().Format(time.RFC3339),
	}
	claimJSON, _ := json.Marshal(claim)

	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	part, err := w.CreateFormField("json")
	if err != nil {
		return err
	}
	part.Write(claimJSON)
	w.Close()

	resp, err := pc.client.Post(url, w.FormDataContentType(), &body)
	if err != nil {
		return fmt.Errorf("set attribute: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("set attribute: status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	return nil
}

// AddAttribute adds a claim attribute (for multi-valued attrs like tags)
func (pc *PerkeepClient) AddAttribute(permanode, attr, value string) error {
	url := pc.server + "/sighelper/camli/sig/sign-and-upload"

	claim := map[string]interface{}{
		"camliVersion": 1,
		"camliType":    "claim",
		"claimType":    "add-attribute",
		"permaNode":    permanode,
		"attribute":    attr,
		"value":        value,
		"claimDate":    time.Now().UTC().Format(time.RFC3339),
	}
	claimJSON, _ := json.Marshal(claim)

	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	part, err := w.CreateFormField("json")
	if err != nil {
		return err
	}
	part.Write(claimJSON)
	w.Close()

	resp, err := pc.client.Post(url, w.FormDataContentType(), &body)
	if err != nil {
		return fmt.Errorf("add attribute: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("add attribute: status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	return nil
}

// SearchByAttr searches for permanodes with a given attribute value
func (pc *PerkeepClient) SearchByAttr(attr, value string) ([]SearchResult, error) {
	url := pc.server + "/my-search/camli/search/query"

	query := map[string]interface{}{
		"constraint": map[string]interface{}{
			"permanode": map[string]interface{}{
				"attr":  attr,
				"value": value,
			},
		},
		"limit": 100,
	}
	queryJSON, _ := json.Marshal(query)

	resp, err := pc.client.Post(url, "application/json", bytes.NewReader(queryJSON))
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("search: status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var result struct {
		Blobs []struct {
			Blob string `json:"blob"`
		} `json:"blobs"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode search response: %w", err)
	}

	var results []SearchResult
	for _, b := range result.Blobs {
		results = append(results, SearchResult{BlobRef: b.Blob})
	}

	return results, nil
}

// Ping checks if the Perkeep server is reachable
func (pc *PerkeepClient) Ping() error {
	resp, err := pc.client.Get(pc.server + "/status/status.json")
	if err != nil {
		return fmt.Errorf("perkeep ping: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("perkeep ping: status %d", resp.StatusCode)
	}
	return nil
}
