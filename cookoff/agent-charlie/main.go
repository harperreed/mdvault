// ABOUTME: Entry point for mdfriend CLI, dispatching between 'tui' and 'daemon' subcommands
// ABOUTME: with flag parsing for config path and workdir override.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/harper/mdfriend/cmd"
)

var (
	version = "dev"
)

func main() {
	// Global flags
	configPath := flag.String("config", "", "path to config file (default: ~/.config/mdfriend/config.toml)")
	showVersion := flag.Bool("version", false, "show version")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "mdfriend - TUI markdown manager backed by Perkeep\n\n")
		fmt.Fprintf(os.Stderr, "Usage:\n")
		fmt.Fprintf(os.Stderr, "  mdfriend [flags] <command>\n\n")
		fmt.Fprintf(os.Stderr, "Commands:\n")
		fmt.Fprintf(os.Stderr, "  tui      Launch the interactive TUI\n")
		fmt.Fprintf(os.Stderr, "  daemon   Start the file watcher daemon\n\n")
		fmt.Fprintf(os.Stderr, "Flags:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	if *showVersion {
		fmt.Printf("mdfriend %s\n", version)
		os.Exit(0)
	}

	args := flag.Args()
	if len(args) == 0 {
		// Default to TUI mode
		args = []string{"tui"}
	}

	var err error
	switch args[0] {
	case "tui":
		err = cmd.RunTUI(*configPath)
	case "daemon":
		err = cmd.RunDaemon(*configPath)
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", args[0])
		flag.Usage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
