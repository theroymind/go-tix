package backend

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/theroymind/go-tix/contracts/ticket"
)

// FindDirectory finds the .tix directory for startDirectory: the nearest one at or above it,
// else the one in the first worktree of the git repo startDirectory is in.
func FindDirectory(startDirectory string) (string, error) {
	directory, err := filepath.Abs(startDirectory)
	if err != nil {
		return "", err
	}
	if found, ok := walkUp(directory); ok {
		return found, nil
	}
	if found, ok := firstWorktreeDirectory(directory); ok {
		return found, nil
	}
	return "", ErrNotInRepository
}

// walkUp returns the nearest .tix directory at or above directory.
func walkUp(directory string) (string, bool) {
	for {
		candidate := filepath.Join(directory, ticket.DirectoryName)
		if isDirectory(candidate) {
			return candidate, true
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			return "", false
		}
		directory = parent
	}
}

// firstWorktreeDirectory returns the .tix directory of the first worktree of the git repo directory is in.
// A missing git, a folder outside any repo, or a bare repo finds nothing.
func firstWorktreeDirectory(directory string) (string, bool) {
	command := exec.Command("git", "rev-parse", "--git-common-dir")
	command.Dir = directory
	output, err := command.Output() // stderr is captured, so git's own complaint stays off the terminal
	if err != nil {
		return "", false
	}
	commonDirectory := strings.TrimSpace(string(output))
	if !filepath.IsAbs(commonDirectory) {
		commonDirectory = filepath.Join(directory, commonDirectory)
	}
	if filepath.Base(commonDirectory) != gitDirectoryName {
		return "", false
	}
	candidate := filepath.Join(filepath.Dir(commonDirectory), ticket.DirectoryName)
	return candidate, isDirectory(candidate)
}

func isDirectory(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
