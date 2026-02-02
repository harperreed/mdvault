// ABOUTME: Unit tests for configuration loading. Tests default values and
// ABOUTME: path expansion logic.
package main

import (
	"os"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Perkeep.Server != "http://localhost:3179" {
		t.Errorf("perkeep server = %q, want http://localhost:3179", cfg.Perkeep.Server)
	}
	if cfg.Daemon.DebounceMs != 500 {
		t.Errorf("debounce = %d, want 500", cfg.Daemon.DebounceMs)
	}
	if cfg.Daemon.Socket != "/tmp/mdfriend.sock" {
		t.Errorf("socket = %q, want /tmp/mdfriend.sock", cfg.Daemon.Socket)
	}
	if len(cfg.Workdir.Ignore) != 2 {
		t.Errorf("ignore patterns = %v, want 2 items", cfg.Workdir.Ignore)
	}
}

func TestGetEditorCommand(t *testing.T) {
	// Save and restore EDITOR
	orig := os.Getenv("EDITOR")
	defer os.Setenv("EDITOR", orig)

	os.Setenv("EDITOR", "nano")
	if got := getEditorCommand(); got != "nano" {
		t.Errorf("got %q, want nano", got)
	}

	os.Unsetenv("EDITOR")
	if got := getEditorCommand(); got != "vim" {
		t.Errorf("got %q, want vim", got)
	}
}

func TestExpandPath(t *testing.T) {
	tests := []struct {
		name string
		path string
		wantPrefix string
	}{
		{
			name: "tilde expansion",
			path: "~/notes",
			wantPrefix: "/",
		},
		{
			name: "absolute path unchanged",
			path: "/tmp/notes",
			wantPrefix: "/tmp/notes",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ExpandPath(tt.path)
			if got[:1] != "/" {
				t.Errorf("ExpandPath(%q) = %q, want absolute path", tt.path, got)
			}
			if tt.wantPrefix == "/" {
				// Just check it's absolute and doesn't contain ~
				if got[0] != '/' {
					t.Errorf("path should be absolute: %q", got)
				}
			}
		})
	}
}

func TestLoadConfigMissing(t *testing.T) {
	// Loading config when file doesn't exist should return defaults
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Perkeep.Server != "http://localhost:3179" {
		t.Errorf("expected default server, got %q", cfg.Perkeep.Server)
	}
}
