// ABOUTME: Unit tests for config loading, verifying defaults, TOML parsing,
// ABOUTME: home directory expansion, and editor command detection.
package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Perkeep.Server != "http://localhost:3179" {
		t.Errorf("Default server = %q, want %q", cfg.Perkeep.Server, "http://localhost:3179")
	}

	if cfg.Daemon.DebounceMs != 500 {
		t.Errorf("Default debounce = %d, want 500", cfg.Daemon.DebounceMs)
	}

	if cfg.Daemon.Socket != "/tmp/mdfriend.sock" {
		t.Errorf("Default socket = %q, want /tmp/mdfriend.sock", cfg.Daemon.Socket)
	}

	if len(cfg.Workdir.Ignore) != 2 {
		t.Errorf("Default ignore count = %d, want 2", len(cfg.Workdir.Ignore))
	}
}

func TestLoadFromNonexistent(t *testing.T) {
	cfg, err := LoadFrom("/nonexistent/path/config.toml")
	if err != nil {
		t.Fatalf("LoadFrom nonexistent should not error, got: %v", err)
	}

	// Should return defaults
	if cfg.Perkeep.Server != "http://localhost:3179" {
		t.Errorf("Fallback server = %q, want default", cfg.Perkeep.Server)
	}
}

func TestLoadFromValidFile(t *testing.T) {
	dir := t.TempDir()
	configFile := filepath.Join(dir, "config.toml")

	content := `
[perkeep]
server = "http://myserver:4000"

[workdir]
path = "/my/notes"
ignore = ["*.bak"]

[editor]
command = "nano"

[daemon]
socket = "/tmp/custom.sock"
debounce_ms = 1000
`

	if err := os.WriteFile(configFile, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadFrom(configFile)
	if err != nil {
		t.Fatalf("LoadFrom error: %v", err)
	}

	if cfg.Perkeep.Server != "http://myserver:4000" {
		t.Errorf("Server = %q, want http://myserver:4000", cfg.Perkeep.Server)
	}
	if cfg.Workdir.Path != "/my/notes" {
		t.Errorf("Workdir.Path = %q, want /my/notes", cfg.Workdir.Path)
	}
	if cfg.Editor.Command != "nano" {
		t.Errorf("Editor.Command = %q, want nano", cfg.Editor.Command)
	}
	if cfg.Daemon.DebounceMs != 1000 {
		t.Errorf("Daemon.DebounceMs = %d, want 1000", cfg.Daemon.DebounceMs)
	}
	if cfg.Daemon.Socket != "/tmp/custom.sock" {
		t.Errorf("Daemon.Socket = %q, want /tmp/custom.sock", cfg.Daemon.Socket)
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
	configFile := filepath.Join(dir, "bad.toml")

	if err := os.WriteFile(configFile, []byte("not [valid toml {{{"), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := LoadFrom(configFile)
	if err == nil {
		t.Error("Expected error for invalid TOML, got nil")
	}
}

func TestExpandedWorkdir(t *testing.T) {
	home, _ := os.UserHomeDir()

	cfg := Config{
		Workdir: WorkdirConfig{
			Path: "~/documents/notes",
		},
	}

	got := cfg.ExpandedWorkdir()
	want := filepath.Join(home, "documents/notes")
	if got != want {
		t.Errorf("ExpandedWorkdir() = %q, want %q", got, want)
	}
}
