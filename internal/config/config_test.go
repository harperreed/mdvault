// ABOUTME: Tests for config loading, defaults, and TOML parsing.
// ABOUTME: Verifies default values, file loading, and home directory expansion.
package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefault(t *testing.T) {
	cfg := Default()

	if cfg.Perkeep.Server != "http://localhost:3179" {
		t.Errorf("Perkeep.Server = %q, want %q", cfg.Perkeep.Server, "http://localhost:3179")
	}

	if cfg.Daemon.Socket != "/tmp/mdfriend.sock" {
		t.Errorf("Daemon.Socket = %q, want %q", cfg.Daemon.Socket, "/tmp/mdfriend.sock")
	}

	if cfg.Daemon.DebounceMs != 500 {
		t.Errorf("Daemon.DebounceMs = %d, want %d", cfg.Daemon.DebounceMs, 500)
	}

	if len(cfg.Workdir.Ignore) != 2 {
		t.Errorf("Workdir.Ignore length = %d, want 2", len(cfg.Workdir.Ignore))
	}
}

func TestLoadFromNonExistent(t *testing.T) {
	cfg, err := LoadFrom("/nonexistent/path/config.toml")
	if err != nil {
		t.Fatalf("LoadFrom non-existent should not error, got: %v", err)
	}

	// Should return defaults
	if cfg.Perkeep.Server != "http://localhost:3179" {
		t.Errorf("should have default server, got %q", cfg.Perkeep.Server)
	}
}

func TestLoadFromFile(t *testing.T) {
	dir := t.TempDir()
	cfgFile := filepath.Join(dir, "config.toml")

	content := `
[perkeep]
server = "http://myserver:3179"

[workdir]
path = "/custom/notes"
ignore = ["*.bak"]

[daemon]
socket = "/tmp/custom.sock"
debounce_ms = 1000
`
	if err := os.WriteFile(cfgFile, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadFrom(cfgFile)
	if err != nil {
		t.Fatalf("LoadFrom failed: %v", err)
	}

	if cfg.Perkeep.Server != "http://myserver:3179" {
		t.Errorf("Perkeep.Server = %q, want %q", cfg.Perkeep.Server, "http://myserver:3179")
	}
	if cfg.Workdir.Path != "/custom/notes" {
		t.Errorf("Workdir.Path = %q, want %q", cfg.Workdir.Path, "/custom/notes")
	}
	if cfg.Daemon.DebounceMs != 1000 {
		t.Errorf("Daemon.DebounceMs = %d, want 1000", cfg.Daemon.DebounceMs)
	}
	if cfg.Daemon.Socket != "/tmp/custom.sock" {
		t.Errorf("Daemon.Socket = %q, want %q", cfg.Daemon.Socket, "/tmp/custom.sock")
	}
}

func TestExpandHome(t *testing.T) {
	home, _ := os.UserHomeDir()

	tests := []struct {
		input string
		want  string
	}{
		{"~/notes", filepath.Join(home, "notes")},
		{"/absolute/path", "/absolute/path"},
		{"relative/path", "relative/path"},
		{"", ""},
	}

	for _, tt := range tests {
		got := expandHome(tt.input)
		if got != tt.want {
			t.Errorf("expandHome(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestLoadFromInvalidToml(t *testing.T) {
	dir := t.TempDir()
	cfgFile := filepath.Join(dir, "config.toml")

	if err := os.WriteFile(cfgFile, []byte("not valid [[[toml"), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := LoadFrom(cfgFile)
	if err == nil {
		t.Error("LoadFrom should error on invalid TOML")
	}
}

func TestEditorDefault(t *testing.T) {
	// editorDefault should return something
	result := editorDefault()
	if result == "" {
		t.Error("editorDefault should not return empty string")
	}
}
