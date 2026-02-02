// ABOUTME: CLI command handler for the 'tui' subcommand, initializing the index
// ABOUTME: and launching the interactive bubbletea terminal interface.
package cmd

import (
	"fmt"
	"os"

	"github.com/harper/mdfriend/pkg/config"
	"github.com/harper/mdfriend/pkg/index"
	"github.com/harper/mdfriend/pkg/tui"
)

// RunTUI executes the TUI command.
func RunTUI(configPath string) error {
	cfg, err := loadConfig(configPath)
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	workdir := cfg.ExpandedWorkdir()

	// Verify workdir exists
	info, err := os.Stat(workdir)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("workdir does not exist: %s\nCreate it with: mkdir -p %s", workdir, workdir)
		}
		return fmt.Errorf("checking workdir: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("workdir is not a directory: %s", workdir)
	}

	// Build index
	idx := index.New(workdir)
	if err := idx.Build(); err != nil {
		return fmt.Errorf("building index: %w", err)
	}

	noteCount := len(idx.AllPaths())
	fmt.Fprintf(os.Stderr, "Indexed %d notes from %s\n", noteCount, workdir)

	// Run TUI
	return tui.Run(idx, cfg.Editor.Command)
}

func loadConfig(path string) (config.Config, error) {
	if path != "" {
		return config.LoadFrom(path)
	}
	return config.Load()
}
