// ABOUTME: Entrypoint for mdfriend. Dispatches between daemon mode (watch+sync)
// ABOUTME: and TUI mode (interactive note browser/editor).
package main

import (
	"fmt"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

const usage = `mdfriend - TUI markdown manager backed by Perkeep

Usage:
  mdfriend tui       Start the interactive TUI
  mdfriend daemon    Start the sync daemon
  mdfriend help      Show this help

Configuration: ~/.config/mdfriend/config.toml
`

func main() {
	if len(os.Args) < 2 {
		// Default to TUI mode
		runTUI()
		return
	}

	switch os.Args[1] {
	case "tui":
		runTUI()
	case "daemon":
		runDaemon()
	case "help", "--help", "-h":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", os.Args[1])
		fmt.Print(usage)
		os.Exit(1)
	}
}

func runTUI() {
	cfg, err := LoadConfig()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	// Ensure workdir exists
	workdir := ExpandPath(cfg.Workdir.Path)
	if err := os.MkdirAll(workdir, 0o755); err != nil {
		log.Fatalf("cannot create workdir %s: %v", workdir, err)
	}

	model := NewModel(cfg)
	p := tea.NewProgram(model, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		log.Fatalf("TUI error: %v", err)
	}
}

func runDaemon() {
	cfg, err := LoadConfig()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	// Ensure workdir exists
	workdir := ExpandPath(cfg.Workdir.Path)
	if err := os.MkdirAll(workdir, 0o755); err != nil {
		log.Fatalf("cannot create workdir %s: %v", workdir, err)
	}
	cfg.Workdir.Path = workdir

	daemon := NewDaemon(cfg)
	if err := daemon.Run(); err != nil {
		log.Fatalf("daemon error: %v", err)
	}
}
