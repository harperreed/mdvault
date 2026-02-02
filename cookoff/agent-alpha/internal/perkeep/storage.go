// ABOUTME: Storage interface and Perkeep client implementation for permanode CRUD.
// ABOUTME: Abstracts Perkeep operations behind an interface for testability.
package perkeep

import (
	"context"
	"time"

	"github.com/harper/mdfriend/internal/domain"
)

// Storage defines the interface for note persistence operations.
type Storage interface {
	// PutNote creates or updates a note's permanode in Perkeep.
	PutNote(ctx context.Context, note *domain.Note) (permanodeRef string, err error)

	// GetNote retrieves a note by its permanode reference.
	GetNote(ctx context.Context, permanodeRef string) (*domain.Note, error)

	// ListNotes returns all known notes from the storage.
	ListNotes(ctx context.Context) ([]*domain.Note, error)

	// DeleteNote removes a note's permanode from active use.
	DeleteNote(ctx context.Context, permanodeRef string) error

	// GetBlobContent retrieves the raw content of a blob by reference.
	GetBlobContent(ctx context.Context, blobRef string) ([]byte, error)

	// LastModified returns the last modification time of a permanode.
	LastModified(ctx context.Context, permanodeRef string) (time.Time, error)
}
