package tix_test

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/theroymind/railyard-cli"
)

func TestCommandsInALinkedWorktreeUseTheFirstWorktreesVault(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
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
			first, linked := gitWorktrees(t)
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

// gitWorktrees makes a git repo with one commit and a linked worktree beside it, and returns both worktrees.
func gitWorktrees(t *testing.T) (first, linked string) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	first = filepath.Join(root, "first")
	linked = filepath.Join(root, "linked")
	git(t, root, "init", "--quiet", first)
	git(t, first, "-c", "user.name=tix", "-c", "user.email=tix@example.com", "commit", "--quiet", "--allow-empty", "-m", "init")
	git(t, first, "worktree", "add", "--quiet", "-b", "linked", linked)
	return first, linked
}

func git(t *testing.T, directory string, arguments ...string) {
	t.Helper()
	command := exec.Command("git", arguments...)
	command.Dir = directory
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", arguments, err, output)
	}
}
