// ABOUTME: In-memory implementation of the Storage interface for testing.
// ABOUTME: Stores notes and blobs in memory, simulating Perkeep operations.
package perkeep

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/harperreed/mdvault/internal/domain"
)

// MockStorage is an in-memory implementation of Storage for testing.
type MockStorage struct {
	mu    sync.RWMutex
	notes map[string]*domain.Note // permanodeRef -> note
	blobs map[string][]byte       // blobRef -> content
	seq   int                     // sequence counter for generating refs
}

// NewMockStorage creates a new empty MockStorage.
func NewMockStorage() *MockStorage {
	return &MockStorage{
		notes: make(map[string]*domain.Note),
		blobs: make(map[string][]byte),
	}
}

// PutNote stores a note and returns a generated permanode reference.
func (m *MockStorage) PutNote(_ context.Context, note *domain.Note) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	ref := note.PermanodeRef
	if ref == "" {
		m.seq++
		ref = fmt.Sprintf("sha1-mock-%d", m.seq)
	}

	stored := *note
	stored.PermanodeRef = ref
	stored.ModTime = time.Now()
	m.notes[ref] = &stored

	// Store content as a blob
	m.seq++
	contentRef := fmt.Sprintf("sha1-content-%d", m.seq)
	m.blobs[contentRef] = []byte(note.Content)

	return ref, nil
}

// GetNote retrieves a note by permanode reference.
func (m *MockStorage) GetNote(_ context.Context, permanodeRef string) (*domain.Note, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	note, ok := m.notes[permanodeRef]
	if !ok {
		return nil, fmt.Errorf("permanode not found: %s", permanodeRef)
	}

	noteCopy := *note
	return &noteCopy, nil
}

// ListNotes returns all stored notes.
func (m *MockStorage) ListNotes(_ context.Context) ([]*domain.Note, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	notes := make([]*domain.Note, 0, len(m.notes))
	for _, note := range m.notes {
		noteCopy := *note
		notes = append(notes, &noteCopy)
	}
	return notes, nil
}

// DeleteNote removes a note from storage.
func (m *MockStorage) DeleteNote(_ context.Context, permanodeRef string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.notes[permanodeRef]; !ok {
		return fmt.Errorf("permanode not found: %s", permanodeRef)
	}

	delete(m.notes, permanodeRef)
	return nil
}

// GetBlobContent retrieves a blob's content.
func (m *MockStorage) GetBlobContent(_ context.Context, blobRef string) ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	data, ok := m.blobs[blobRef]
	if !ok {
		return nil, fmt.Errorf("blob not found: %s", blobRef)
	}

	result := make([]byte, len(data))
	copy(result, data)
	return result, nil
}

// LastModified returns the modification time of the stored note.
func (m *MockStorage) LastModified(_ context.Context, permanodeRef string) (time.Time, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	note, ok := m.notes[permanodeRef]
	if !ok {
		return time.Time{}, fmt.Errorf("permanode not found: %s", permanodeRef)
	}

	return note.ModTime, nil
}

// NoteCount returns the number of stored notes (test helper).
func (m *MockStorage) NoteCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.notes)
}
