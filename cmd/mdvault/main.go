// ABOUTME: Entry point for mdvault - a TUI markdown manager backed by Perkeep.
// ABOUTME: Supports 'daemon' and 'tui' subcommands for background sync and interactive use.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/harperreed/mdvault/internal/config"
	"github.com/harperreed/mdvault/internal/daemon"
	"github.com/harperreed/mdvault/internal/index"
	"github.com/harperreed/mdvault/internal/perkeep"
	syncpkg "github.com/harperreed/mdvault/internal/sync"
	"github.com/harperreed/mdvault/internal/tui"
	"github.com/harperreed/mdvault/internal/watcher"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading config: %v\n", err)
		os.Exit(1)
	}

	switch os.Args[1] {
	case "daemon":
		if err := runDaemon(cfg); err != nil {
			fmt.Fprintf(os.Stderr, "daemon error: %v\n", err)
			os.Exit(1)
		}
	case "tui":
		if err := runTUI(cfg); err != nil {
			fmt.Fprintf(os.Stderr, "tui error: %v\n", err)
			os.Exit(1)
		}
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func runDaemon(cfg config.Config) error {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	// Build the index
	idx := index.New(cfg.Workdir.Path)
	if err := idx.ScanWorkdir(); err != nil {
		return fmt.Errorf("scan workdir: %w", err)
	}

	// Set up the Perkeep storage client
	storage := perkeep.NewClient(cfg.Perkeep.Server, cfg.Perkeep.AuthToken)
	if err := storage.Discover(ctx); err != nil {
		return fmt.Errorf("perkeep discover: %w", err)
	}

	// Set up the filesystem watcher
	w, err := watcher.New(cfg.Workdir.Path, cfg.Daemon.DebounceMs, cfg.Workdir.Ignore)
	if err != nil {
		return fmt.Errorf("create watcher: %w", err)
	}

	// Set up the sync engine
	engine := syncpkg.New(cfg.Workdir.Path, storage, idx)

	// Create and start the daemon server
	srv := daemon.NewServer(cfg.Daemon.Socket, cfg.Workdir.Path, idx, engine, w)
	if err := srv.Start(ctx); err != nil {
		return fmt.Errorf("start daemon: %w", err)
	}

	fmt.Printf("mdvault daemon started (socket: %s, workdir: %s)\n", cfg.Daemon.Socket, cfg.Workdir.Path)

	// Wait for signal
	<-ctx.Done()
	fmt.Println("\nshutting down...")
	return srv.Stop()
}

func runTUI(cfg config.Config) error {
	// Try to connect to a running daemon first
	client := daemon.NewClient(cfg.Daemon.Socket)
	if err := client.Connect(); err == nil {
		// Daemon is running, use connected mode
		defer client.Close()
		app := tui.NewAppWithDaemon(client, cfg.Workdir.Path, cfg.Editor.Command)
		p := tea.NewProgram(app, tea.WithAltScreen())
		_, err := p.Run()
		return err
	}

	// No daemon running, use standalone mode with local index
	idx := index.New(cfg.Workdir.Path)
	if err := idx.ScanWorkdir(); err != nil {
		return fmt.Errorf("scan workdir: %w", err)
	}

	app := tui.NewApp(idx, cfg.Editor.Command)
	p := tea.NewProgram(app, tea.WithAltScreen())
	_, err := p.Run()
	return err
}

func printUsage() {
	fmt.Fprintf(os.Stderr, `mdvault - TUI markdown manager backed by Perkeep

Usage:
  mdvault <command>

Commands:
  daemon    Start the background daemon (watches files, syncs to Perkeep)
  tui       Launch the interactive TUI (connects to daemon or runs standalone)
  help      Show this help message

Configuration:
  ~/.config/mdvault/config.toml

`)
}
