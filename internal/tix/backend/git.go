package backend

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

// GitCommonDirectory returns the absolute path of the common git folder of the repo directory is in: the .git
// folder of its first worktree, which every linked worktree shares.
func GitCommonDirectory(directory string) (string, error) {
	commonDirectory, err := runGit(directory, commonDirectoryArguments...)
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(commonDirectory) {
		commonDirectory = filepath.Join(directory, commonDirectory)
	}
	return commonDirectory, nil
}

// GitPrefix returns the path of directory from the top of its worktree, slash-separated, ending in a slash unless
// it is empty at the top.
func GitPrefix(directory string) (string, error) {
	return runGit(directory, prefixArguments...)
}

// runGit runs git in directory and returns its trimmed stdout. git's stderr stays off the terminal: a failure
// returns it inside the error.
func runGit(directory string, arguments ...string) (string, error) {
	command := exec.Command(gitExecutable, arguments...)
	command.Dir = directory
	output, err := command.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return "", fmt.Errorf("%w: %s", ErrGitFailed, strings.TrimSpace(string(exit.Stderr)))
		}
		return "", fmt.Errorf("%w: %w", ErrGitFailed, err)
	}
	return strings.TrimSpace(string(output)), nil
}
