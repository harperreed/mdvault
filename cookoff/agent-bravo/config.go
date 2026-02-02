// ABOUTME: Configuration loading for mdfriend. Reads TOML config from
// ABOUTME: ~/.config/mdfriend/config.toml with sane defaults for all values.
package main

import (
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

type Config struct {
	Perkeep  PerkeepConfig  `toml:"perkeep"`
	Workdir  WorkdirConfig  `toml:"workdir"`
	Editor   EditorConfig   `toml:"editor"`
	Daemon   DaemonConfig   `toml:"daemon"`
}

type PerkeepConfig struct {
	Server string `toml:"server"`
}

type WorkdirConfig struct {
	Path   string   `toml:"path"`
	Ignore []string `toml:"ignore"`
}

type EditorConfig struct {
	Command string `toml:"command"`
}

type DaemonConfig struct {
	Socket     string `toml:"socket"`
	DebounceMs int    `toml:"debounce_ms"`
}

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

func getEditorCommand() string {
	if e := os.Getenv("EDITOR"); e != "" {
		return e
	}
	return "vim"
}

func LoadConfig() (Config, error) {
	cfg := DefaultConfig()

	configDir, err := os.UserConfigDir()
	if err != nil {
		return cfg, nil
	}

	configPath := filepath.Join(configDir, "mdfriend", "config.toml")
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return cfg, nil
	}

	_, err = toml.DecodeFile(configPath, &cfg)
	if err != nil {
		return cfg, err
	}

	// Expand ~ in workdir path
	if len(cfg.Workdir.Path) > 0 && cfg.Workdir.Path[0] == '~' {
		home, _ := os.UserHomeDir()
		cfg.Workdir.Path = filepath.Join(home, cfg.Workdir.Path[1:])
	}

	return cfg, nil
}

// ExpandPath resolves ~ and makes path absolute
func ExpandPath(path string) string {
	if len(path) > 0 && path[0] == '~' {
		home, _ := os.UserHomeDir()
		path = filepath.Join(home, path[1:])
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	return abs
}
