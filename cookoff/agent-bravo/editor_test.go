// ABOUTME: Unit tests for editor command construction. Tests multi-word editors
// ABOUTME: and fallback to vim.
package main

import (
	"testing"
)

func TestExecCommand(t *testing.T) {
	tests := []struct {
		name     string
		editor   string
		filePath string
		wantCmd  string
		wantArgs []string
	}{
		{
			name:     "simple editor",
			editor:   "vim",
			filePath: "/tmp/test.md",
			wantCmd:  "vim",
			wantArgs: []string{"/tmp/test.md"},
		},
		{
			name:     "editor with flags",
			editor:   "code --wait",
			filePath: "/tmp/test.md",
			wantCmd:  "code",
			wantArgs: []string{"--wait", "/tmp/test.md"},
		},
		{
			name:     "empty editor defaults to vim",
			editor:   "",
			filePath: "/tmp/test.md",
			wantCmd:  "vim",
			wantArgs: []string{"/tmp/test.md"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := execCommand(tt.editor, tt.filePath)
			if cmd.Path == "" && cmd.Args[0] != tt.wantCmd {
				// cmd.Path might be resolved, check Args[0]
				if cmd.Args[0] != tt.wantCmd {
					t.Errorf("cmd name = %q, want %q", cmd.Args[0], tt.wantCmd)
				}
			}
			// Check remaining args
			gotArgs := cmd.Args[1:]
			if len(gotArgs) != len(tt.wantArgs) {
				t.Fatalf("got %d args, want %d: %v", len(gotArgs), len(tt.wantArgs), gotArgs)
			}
			for i, arg := range gotArgs {
				if arg != tt.wantArgs[i] {
					t.Errorf("arg[%d] = %q, want %q", i, arg, tt.wantArgs[i])
				}
			}
		})
	}
}
