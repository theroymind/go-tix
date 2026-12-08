package tix_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/theroymind/go-tix/internal/tix/gittest"
	"github.com/theroymind/railyard-cli"
)

func TestCommandsInALinkedWorktreeUseTheFirstWorktreesVault(t *testing.T) {
	tests := []struct {
		name  string
		check func(t *testing.T, first, linked, id string)
	}{
		{"ls lists the first worktree's tickets", func(t *testing.T, first, linked, id string) {
			_, output := run(t, linked, "ls")
			if !strings.Contains(output, id) {
				t.Errorf("ls output %q does not list %q", output, id)
			}
		}},
		{"path prints a path under the first worktree", func(t *testing.T, first, linked, id string) {
			_, output := run(t, linked, "path", id)
			if !strings.HasPrefix(strings.TrimSpace(output), first+string(filepath.Separator)) {
				t.Errorf("path output %q is not under %q", output, first)
			}
		}},
		{"add writes the note into the first worktree's vault", func(t *testing.T, first, linked, id string) {
			exitCode, output := run(t, linked, "add", "--type", "task", "Name the rivers")
			if exitCode != cli.ExitCodeSuccess {
				t.Fatalf("add exit code = %d, output %q", exitCode, output)
			}
			_, pathOutput := run(t, first, "path", strings.TrimSpace(output))
			readFile(t, strings.TrimSpace(pathOutput))
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			first, linked := gittest.Worktrees(t)
			if exitCode, output := run(t, first, "init", "--prefix", "tx"); exitCode != cli.ExitCodeSuccess {
				t.Fatalf("init exit code = %d, output %q", exitCode, output)
			}
			exitCode, output := run(t, first, "add", "--type", "task", "Draw the map")
			if exitCode != cli.ExitCodeSuccess {
				t.Fatalf("add exit code = %d, output %q", exitCode, output)
			}

			tt.check(t, first, linked, strings.TrimSpace(output))
		})
	}
}
