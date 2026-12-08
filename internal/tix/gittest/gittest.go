// Package gittest makes real git repos and worktrees in temporary directories for tests, skipping a test when git
// is not on PATH.
package gittest

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// Repository returns a new git repo in a temporary directory.
func Repository(t testing.TB) string {
	t.Helper()
	root := temporaryDirectory(t)
	Run(t, root, "init", "--quiet")
	return root
}

// Worktrees returns the first worktree of a new git repo with one commit, and a linked worktree beside it.
func Worktrees(t testing.TB) (first, linked string) {
	t.Helper()
	root := temporaryDirectory(t)
	first = filepath.Join(root, "first")
	linked = filepath.Join(root, "linked")
	Run(t, root, "init", "--quiet", first)
	Run(t, first, "-c", "user.name=tix", "-c", "user.email=tix@example.com", "commit", "--quiet", "--allow-empty", "-m", "init")
	Run(t, first, "worktree", "add", "--quiet", "-b", "linked", linked)
	return first, linked
}

// Run runs git in directory and returns its output, failing the test when git fails.
func Run(t testing.TB, directory string, arguments ...string) string {
	t.Helper()
	command := exec.Command("git", arguments...)
	command.Dir = directory
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", arguments, err, output)
	}
	return string(output)
}

// temporaryDirectory returns a temporary directory with symlinks resolved, as git prints paths, after checking that
// git is on PATH.
func temporaryDirectory(t testing.TB) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return root
}
