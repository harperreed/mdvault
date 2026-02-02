// ABOUTME: Editor utilities. Provides $EDITOR shell-out functionality and
// ABOUTME: command construction for external editor processes.
package main

import (
	"os/exec"
	"strings"
)

// execCommand creates an exec.Cmd for the given editor command and file path.
// Handles multi-word editor commands (e.g., "code --wait").
func execCommand(editor, filePath string) *exec.Cmd {
	parts := strings.Fields(editor)
	if len(parts) == 0 {
		parts = []string{"vim"}
	}

	args := append(parts[1:], filePath)
	cmd := exec.Command(parts[0], args...)
	return cmd
}
