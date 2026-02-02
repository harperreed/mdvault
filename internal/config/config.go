// ABOUTME: Configuration loading and defaults for mdfriend.
// ABOUTME: Reads from ~/.config/mdfriend/config.toml with sensible defaults.
package config

import (
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// Config holds all mdfriend configuration.
type Config struct {
	Perkeep PerkeepConfig `toml:"perkeep"`
	Workdir WorkdirConfig `toml:"workdir"`
	Editor  EditorConfig  `toml:"editor"`
	Daemon  DaemonConfig  `toml:"daemon"`
}

// PerkeepConfig holds Perkeep server connection settings.
type PerkeepConfig struct {
	Server    string `toml:"server"`
	AuthToken string `toml:"auth_token"`
}

// WorkdirConfig holds the local workdir settings.
type WorkdirConfig struct {
	Path   string   `toml:"path"`
	Ignore []string `toml:"ignore"`
}

// EditorConfig holds the editor command settings.
type EditorConfig struct {
	Command string `toml:"command"`
}

// DaemonConfig holds daemon process settings.
type DaemonConfig struct {
	Socket     string `toml:"socket"`
	DebounceMs int    `toml:"debounce_ms"`
}

// Default returns a Config with sensible defaults.
func Default() Config {
	home, _ := os.UserHomeDir()
	return Config{
		Perkeep: PerkeepConfig{
			Server: "http://localhost:3179",
		},
		Workdir: WorkdirConfig{
			Path:   filepath.Join(home, "notes"),
			Ignore: []string{"*.tmp", ".DS_Store"},
		},
		Editor: EditorConfig{
			Command: editorDefault(),
		},
		Daemon: DaemonConfig{
			Socket:     "/tmp/mdfriend.sock",
			DebounceMs: 500,
		},
	}
}

// Load reads the config file from the default path, merging with defaults.
func Load() (Config, error) {
	return LoadFrom(defaultConfigPath())
}

// LoadFrom reads the config file from the given path, merging with defaults.
func LoadFrom(path string) (Config, error) {
	cfg := Default()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			// No config file is fine, use defaults
			return cfg, nil
		}
		return cfg, err
	}

	if err := toml.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}

	// Expand ~ in workdir path
	cfg.Workdir.Path = expandHome(cfg.Workdir.Path)

	return cfg, nil
}

// defaultConfigPath returns the path to the config file.
func defaultConfigPath() string {
	configDir, err := os.UserConfigDir()
	if err != nil {
		configDir = filepath.Join(os.Getenv("HOME"), ".config")
	}
	return filepath.Join(configDir, "mdfriend", "config.toml")
}

// expandHome replaces a leading ~ with the user's home directory.
func expandHome(path string) string {
	if len(path) == 0 {
		return path
	}
	if path[0] == '~' {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, path[1:])
	}
	return path
}

// editorDefault returns the default editor command from environment.
func editorDefault() string {
	if editor := os.Getenv("EDITOR"); editor != "" {
		return editor
	}
	if editor := os.Getenv("VISUAL"); editor != "" {
		return editor
	}
	return "vim"
}
