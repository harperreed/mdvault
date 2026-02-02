// ABOUTME: Sync logic between local workdir and Perkeep. Handles uploading
// ABOUTME: markdown content as blobs and creating/updating permanode claims.
package main

import (
	"log"
	"os"
	"path/filepath"
)

// Syncer handles synchronization between local files and Perkeep
type Syncer struct {
	idx     *Index
	pk      *PerkeepClient
	workdir string
}

func NewSyncer(idx *Index, pk *PerkeepClient, workdir string) *Syncer {
	return &Syncer{
		idx:     idx,
		pk:      pk,
		workdir: workdir,
	}
}

// SyncNote uploads a note to Perkeep, creating or updating its permanode
func (s *Syncer) SyncNote(relPath string) error {
	note := s.idx.GetNote(relPath)
	if note == nil {
		return nil
	}

	// Upload content blob
	blobRef, err := s.pk.UploadBlob([]byte(note.Content))
	if err != nil {
		return err
	}

	// Create permanode if needed
	if note.Permanode == "" {
		pn, err := s.pk.CreatePermanode()
		if err != nil {
			return err
		}
		note.Permanode = pn
	}

	// Set content reference
	if err := s.pk.SetAttribute(note.Permanode, "camliContent", blobRef); err != nil {
		return err
	}

	// Set title
	if err := s.pk.SetAttribute(note.Permanode, "title", note.Title); err != nil {
		return err
	}

	// Set tags (clear old ones by setting, then add extras)
	if len(note.Tags) > 0 {
		if err := s.pk.SetAttribute(note.Permanode, "tag", note.Tags[0]); err != nil {
			return err
		}
		for _, tag := range note.Tags[1:] {
			if err := s.pk.AddAttribute(note.Permanode, "tag", tag); err != nil {
				return err
			}
		}
	}

	// Set the mdfriend-specific path attribute for mapping
	if err := s.pk.SetAttribute(note.Permanode, "mdfriend:path", relPath); err != nil {
		return err
	}

	log.Printf("synced %s -> permanode %s", relPath, note.Permanode)
	return nil
}

// SyncAll syncs all indexed notes to Perkeep
func (s *Syncer) SyncAll() error {
	notes := s.idx.AllNotes()
	for _, note := range notes {
		if err := s.SyncNote(note.RelPath); err != nil {
			log.Printf("sync error for %s: %v", note.RelPath, err)
			// Continue syncing other notes
		}
	}
	return nil
}

// HandleDelete handles a deleted file
func (s *Syncer) HandleDelete(relPath string) {
	// Remove from index
	s.idx.RemoveNote(relPath)
	// Note: we don't delete from Perkeep — permanodes are forever
	log.Printf("removed %s from index (permanode preserved in Perkeep)", relPath)
}

// CreateNote creates a new markdown file in the workdir
func (s *Syncer) CreateNote(relPath, content string) error {
	absPath := filepath.Join(s.workdir, relPath)

	// Ensure parent directory exists
	if err := os.MkdirAll(filepath.Dir(absPath), 0o755); err != nil {
		return err
	}

	if err := os.WriteFile(absPath, []byte(content), 0o644); err != nil {
		return err
	}

	// Update index
	return s.idx.UpdateNote(relPath)
}
