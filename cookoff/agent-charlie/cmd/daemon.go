// ABOUTME: CLI command handler for the 'daemon' subcommand, running the filesystem watcher
// ABOUTME: and sync loop as a long-running background process.
package cmd

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/harper/mdfriend/pkg/index"
	"github.com/harper/mdfriend/pkg/watcher"
)

// RunDaemon executes the daemon command.
func RunDaemon(configPath string) error {
	cfg, err := loadConfig(configPath)
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	workdir := cfg.ExpandedWorkdir()

	// Verify workdir exists
	if _, err := os.Stat(workdir); err != nil {
		return fmt.Errorf("workdir error: %w", err)
	}

	// Build initial index
	idx := index.New(workdir)
	if err := idx.Build(); err != nil {
		return fmt.Errorf("building index: %w", err)
	}

	fmt.Fprintf(os.Stderr, "mdfriend daemon: watching %s (%d notes indexed)\n",
		workdir, len(idx.AllPaths()))

	// Start watcher
	w, err := watcher.New(workdir, cfg.Daemon.DebounceMs, cfg.Workdir.Ignore)
	if err != nil {
		return fmt.Errorf("creating watcher: %w", err)
	}

	if err := w.Start(); err != nil {
		return fmt.Errorf("starting watcher: %w", err)
	}
	defer w.Stop()

	// Handle signals for graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	fmt.Fprintf(os.Stderr, "Watching for changes... (Ctrl+C to stop)\n")

	// Main event loop
	for {
		select {
		case ev := <-w.Events():
			handleWatchEvent(idx, ev)

		case sig := <-sigCh:
			fmt.Fprintf(os.Stderr, "\nReceived %s, shutting down...\n", sig)
			return nil
		}
	}
}

func handleWatchEvent(idx *index.Index, ev watcher.Event) {
	switch ev.Type {
	case watcher.FileCreated:
		fmt.Fprintf(os.Stderr, "[+] %s\n", ev.RelPath)
		idx.UpdateFile(ev.RelPath)

	case watcher.FileModified:
		fmt.Fprintf(os.Stderr, "[~] %s\n", ev.RelPath)
		idx.UpdateFile(ev.RelPath)

	case watcher.FileDeleted:
		fmt.Fprintf(os.Stderr, "[-] %s\n", ev.RelPath)
		idx.RemoveFile(ev.RelPath)
	}

	// TODO: Sync to Perkeep here
	// perkeepClient.UploadNote(...)
}
