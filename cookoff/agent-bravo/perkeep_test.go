// ABOUTME: Unit tests for the Perkeep client. Tests client construction and
// ABOUTME: verifies HTTP interactions with a mock server.
package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewPerkeepClient(t *testing.T) {
	pc := NewPerkeepClient("http://localhost:3179")
	if pc.server != "http://localhost:3179" {
		t.Errorf("server = %q, want http://localhost:3179", pc.server)
	}

	// Trailing slash should be trimmed
	pc = NewPerkeepClient("http://localhost:3179/")
	if pc.server != "http://localhost:3179" {
		t.Errorf("server = %q, want http://localhost:3179 (trimmed)", pc.server)
	}
}

func TestPerkeepPing(t *testing.T) {
	// Test successful ping
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/status/status.json" {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	pc := NewPerkeepClient(server.URL)
	if err := pc.Ping(); err != nil {
		t.Errorf("ping should succeed: %v", err)
	}
}

func TestPerkeepPingFailure(t *testing.T) {
	pc := NewPerkeepClient("http://localhost:1") // unreachable
	if err := pc.Ping(); err == nil {
		t.Error("ping should fail for unreachable server")
	}
}

func TestPerkeepUploadBlob(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/bs-and-maybe-also-index/camli/upload" {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"received": []map[string]string{
					{"blobRef": "sha224-abc123"},
				},
			})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	pc := NewPerkeepClient(server.URL)
	ref, err := pc.UploadBlob([]byte("# Test Note"))
	if err != nil {
		t.Fatalf("upload should succeed: %v", err)
	}
	if ref != "sha224-abc123" {
		t.Errorf("blobref = %q, want sha224-abc123", ref)
	}
}

func TestPerkeepSetAttribute(t *testing.T) {
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"ok": "true"})
	}))
	defer server.Close()

	pc := NewPerkeepClient(server.URL)
	err := pc.SetAttribute("sha224-perm1", "title", "My Note")
	if err != nil {
		t.Fatalf("set attribute should succeed: %v", err)
	}
	if gotPath != "/sighelper/camli/sig/sign-and-upload" {
		t.Errorf("path = %q, want /sighelper/camli/sig/sign-and-upload", gotPath)
	}
}

func TestPerkeepSearchByAttr(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/my-search/camli/search/query" {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"blobs": []map[string]string{
					{"blob": "sha224-result1"},
					{"blob": "sha224-result2"},
				},
			})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	pc := NewPerkeepClient(server.URL)
	results, err := pc.SearchByAttr("tag", "golang")
	if err != nil {
		t.Fatalf("search should succeed: %v", err)
	}
	if len(results) != 2 {
		t.Errorf("got %d results, want 2", len(results))
	}
}
