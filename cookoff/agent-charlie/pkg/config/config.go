// ABOUTME: Configuration management for mdfriend, handling TOML config file parsing
// ABOUTME: and providing sensible defaults for workdir, perkeep, editor, and daemon settings.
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
	Server string `toml:"server"`
}

// WorkdirConfig holds working directory settings.
type WorkdirConfig struct {
	Path   string   `toml:"path"`
	Ignore []string `toml:"ignore"`
}

// EditorConfig holds editor settings.
type EditorConfig struct {
	Command string `toml:"command"`
}

// DaemonConfig holds daemon process settings.
type DaemonConfig struct {
	Socket     string `toml:"socket"`
	DebounceMs int    `toml:"debounce_ms"`
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() Config {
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
			Command: getEditorCommand(),
		},
		Daemon: DaemonConfig{
			Socket:     "/tmp/mdfriend.sock",
			DebounceMs: 500,
		},
	}
}

// Load reads config from the default location (~/.config/mdfriend/config.toml).
// If the file doesn't exist, it returns default config.
func Load() (Config, error) {
	return LoadFrom(defaultConfigPath())
}

// LoadFrom reads config from a specific path. Falls back to defaults for
// any values not specified in the file.
func LoadFrom(path string) (Config, error) {
	cfg := DefaultConfig()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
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

// ExpandedWorkdir returns the fully expanded workdir path.
func (c Config) ExpandedWorkdir() string {
	return expandHome(c.Workdir.Path)
}

func defaultConfigPath() string {
	configDir, err := os.UserConfigDir()
	if err != nil {
		configDir = filepath.Join(os.Getenv("HOME"), ".config")
	}
	return filepath.Join(configDir, "mdfriend", "config.toml")
}

func expandHome(path string) string {
	if len(path) > 0 && path[0] == '~' {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, path[1:])
	}
	return path
}

func getEditorCommand() string {
	if editor := os.Getenv("EDITOR"); editor != "" {
		return editor
	}
	if visual := os.Getenv("VISUAL"); visual != "" {
		return visual
	}
	return "vim"
}
