// ABOUTME: Tests for the Storage interface using the MockStorage implementation.
// ABOUTME: Verifies CRUD operations, blob storage, and error cases.
package perkeep

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/harper/mdfriend/internal/domain"
)

func TestMockStoragePutAndGet(t *testing.T) {
	store := NewMockStorage()
	ctx := context.Background()

	note := &domain.Note{
		Path:    "test.md",
		Title:   "Test Note",
		Content: "# Test\n\nContent here",
		Tags:    []string{"go", "test"},
	}

	ref, err := store.PutNote(ctx, note)
	if err != nil {
		t.Fatalf("PutNote failed: %v", err)
	}
	if ref == "" {
		t.Fatal("PutNote returned empty ref")
	}

	got, err := store.GetNote(ctx, ref)
	if err != nil {
		t.Fatalf("GetNote failed: %v", err)
	}

	if got.Path != "test.md" {
		t.Errorf("Path = %q, want %q", got.Path, "test.md")
	}
	if got.Title != "Test Note" {
		t.Errorf("Title = %q, want %q", got.Title, "Test Note")
	}
	if got.Content != "# Test\n\nContent here" {
		t.Errorf("Content = %q, want original", got.Content)
	}
	if got.PermanodeRef != ref {
		t.Errorf("PermanodeRef = %q, want %q", got.PermanodeRef, ref)
	}
}

func TestMockStorageList(t *testing.T) {
	store := NewMockStorage()
	ctx := context.Background()

	notes := []*domain.Note{
		{Path: "a.md", Title: "A"},
		{Path: "b.md", Title: "B"},
		{Path: "c.md", Title: "C"},
	}

	for _, n := range notes {
		if _, err := store.PutNote(ctx, n); err != nil {
			t.Fatalf("PutNote failed: %v", err)
		}
	}

	listed, err := store.ListNotes(ctx)
	if err != nil {
		t.Fatalf("ListNotes failed: %v", err)
	}

	if len(listed) != 3 {
		t.Errorf("ListNotes returned %d, want 3", len(listed))
	}
}

func TestMockStorageDelete(t *testing.T) {
	store := NewMockStorage()
	ctx := context.Background()

	ref, err := store.PutNote(ctx, &domain.Note{Path: "del.md", Title: "Delete Me"})
	if err != nil {
		t.Fatal(err)
	}

	if err := store.DeleteNote(ctx, ref); err != nil {
		t.Fatalf("DeleteNote failed: %v", err)
	}

	_, err = store.GetNote(ctx, ref)
	if err == nil {
		t.Error("GetNote after delete should fail")
	}
}

func TestMockStorageDeleteNotFound(t *testing.T) {
	store := NewMockStorage()
	ctx := context.Background()

	err := store.DeleteNote(ctx, "nonexistent")
	if err == nil {
		t.Error("DeleteNote of nonexistent should fail")
	}
}

func TestMockStorageGetNotFound(t *testing.T) {
	store := NewMockStorage()
	ctx := context.Background()

	_, err := store.GetNote(ctx, "nonexistent")
	if err == nil {
		t.Error("GetNote of nonexistent should fail")
	}
}

func TestMockStorageNoteCount(t *testing.T) {
	store := NewMockStorage()
	ctx := context.Background()

	if store.NoteCount() != 0 {
		t.Error("empty store should have count 0")
	}

	store.PutNote(ctx, &domain.Note{Path: "a.md"})
	store.PutNote(ctx, &domain.Note{Path: "b.md"})

	if store.NoteCount() != 2 {
		t.Errorf("NoteCount = %d, want 2", store.NoteCount())
	}
}

func TestMockStorageUpdateExisting(t *testing.T) {
	store := NewMockStorage()
	ctx := context.Background()

	ref, err := store.PutNote(ctx, &domain.Note{
		Path:    "update.md",
		Title:   "Original",
		Content: "old content",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Update with the same permanode ref
	_, err = store.PutNote(ctx, &domain.Note{
		Path:         "update.md",
		Title:        "Updated",
		Content:      "new content",
		PermanodeRef: ref,
	})
	if err != nil {
		t.Fatal(err)
	}

	got, err := store.GetNote(ctx, ref)
	if err != nil {
		t.Fatal(err)
	}

	if got.Title != "Updated" {
		t.Errorf("Title = %q, want %q", got.Title, "Updated")
	}
	if got.Content != "new content" {
		t.Errorf("Content = %q, want %q", got.Content, "new content")
	}
}

func TestStorageInterfaceCompliance(t *testing.T) {
	// Compile-time check that MockStorage implements Storage
	var _ Storage = (*MockStorage)(nil)
	// Compile-time check that Client implements Storage
	var _ Storage = (*Client)(nil)
}

func TestClientHTTPDescribe(t *testing.T) {
	// Test the HTTP client against a mock server using the real Perkeep response format
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/my-search/camli/search/describe" {
			ref := r.URL.Query().Get("blobref")
			result := map[string]interface{}{
				"meta": map[string]interface{}{
					ref: map[string]interface{}{
						"permanode": map[string]interface{}{
							"attr": map[string][]string{
								"title":         {"Test Note"},
								"mdfriend:path": {"test.md"},
								"camliContent":  {"sha1-abc123"},
							},
						},
					},
				},
			}
			json.NewEncoder(w).Encode(result)
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()

	client := NewClient(server.URL, "")
	client.searchRoot = "/my-search/"
	attrs, _, err := client.describe(context.Background(), "sha1-perm-1")
	if err != nil {
		t.Fatalf("describe failed: %v", err)
	}

	if attrs["title"] != "Test Note" {
		t.Errorf("title = %q, want %q", attrs["title"], "Test Note")
	}
	if attrs["mdfriend:path"] != "test.md" {
		t.Errorf("path = %q, want %q", attrs["mdfriend:path"], "test.md")
	}
}

func TestClientHTTPSearch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/my-search/camli/search/query" {
			result := map[string]interface{}{
				"blobs": []map[string]string{
					{"blob": "sha1-perm-1"},
					{"blob": "sha1-perm-2"},
				},
			}
			json.NewEncoder(w).Encode(result)
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()

	client := NewClient(server.URL, "")
	client.searchRoot = "/my-search/"
	refs, err := client.searchByAttribute(context.Background(), "mdfriend:path")
	if err != nil {
		t.Fatalf("search failed: %v", err)
	}

	if len(refs) != 2 {
		t.Fatalf("search returned %d refs, want 2", len(refs))
	}
	if refs[0] != "sha1-perm-1" {
		t.Errorf("refs[0] = %q, want %q", refs[0], "sha1-perm-1")
	}
}

func TestClientHTTPUpload(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/bs-and-maybe-also-index/camli/upload" {
			// Perkeep echoes back the blobRef from the multipart field name
			result := map[string]interface{}{
				"received": []map[string]string{
					{"blobRef": "sha1-uploaded-1"},
				},
			}
			json.NewEncoder(w).Encode(result)
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()

	client := NewClient(server.URL, "")
	client.blobRoot = "/bs-and-maybe-also-index/"
	ref, err := client.uploadBlob(context.Background(), []byte("test content"))
	if err != nil {
		t.Fatalf("uploadBlob failed: %v", err)
	}

	if ref != "sha1-uploaded-1" {
		t.Errorf("ref = %q, want %q", ref, "sha1-uploaded-1")
	}
}
