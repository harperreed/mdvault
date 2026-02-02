// ABOUTME: Entry point for the mdfriend binary with daemon and tui subcommands.
// ABOUTME: Handles CLI argument parsing and wires all components together.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/harper/mdfriend/internal/config"
	"github.com/harper/mdfriend/internal/daemon"
	"github.com/harper/mdfriend/internal/index"
	"github.com/harper/mdfriend/internal/perkeep"
	syncpkg "github.com/harper/mdfriend/internal/sync"
	"github.com/harper/mdfriend/internal/tui"
	"github.com/harper/mdfriend/internal/watcher"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	switch os.Args[1] {
	case "daemon":
		runDaemon(cfg)
	case "tui":
		runTUI(cfg)
	case "help", "--help", "-h":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func runDaemon(cfg config.Config) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Set up signal handling
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// Initialize components
	idx := index.New(cfg.Workdir.Path)
	fmt.Printf("Scanning workdir: %s\n", cfg.Workdir.Path)
	if err := idx.ScanWorkdir(); err != nil {
		fmt.Fprintf(os.Stderr, "Error scanning workdir: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Indexed %d notes\n", idx.NoteCount())

	storage := perkeep.NewClient(cfg.Perkeep.Server)
	syncEngine := syncpkg.New(cfg.Workdir.Path, storage, idx)

	w, err := watcher.New(cfg.Workdir.Path, cfg.Daemon.DebounceMs, cfg.Workdir.Ignore)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating watcher: %v\n", err)
		os.Exit(1)
	}

	server := daemon.NewServer(cfg.Daemon.Socket, cfg.Workdir.Path, idx, syncEngine, w)

	fmt.Printf("Starting daemon on %s\n", cfg.Daemon.Socket)
	if err := server.Start(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error starting daemon: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Daemon running. Press Ctrl+C to stop.")

	// Wait for signal
	<-sigCh
	fmt.Println("\nShutting down...")
	server.Stop()
}

func runTUI(cfg config.Config) {
	client := daemon.NewClient(cfg.Daemon.Socket)
	if err := client.Connect(); err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting to daemon: %v\n", err)
		fmt.Fprintf(os.Stderr, "Is the daemon running? Start it with: mdfriend daemon\n")
		os.Exit(1)
	}
	defer client.Close()

	model := tui.NewModel(client, cfg.Workdir.Path, cfg.Editor.Command)
	p := tea.NewProgram(model, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running TUI: %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`mdfriend - TUI markdown manager backed by Perkeep

Usage:
  mdfriend <command>

Commands:
  daemon    Start the background sync daemon
  tui       Launch the TUI interface (requires daemon running)
  help      Show this help message

Configuration:
  ~/.config/mdfriend/config.toml`)
}
