package tix

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/theroymind/go-tix/contracts/ticket"
	"github.com/theroymind/go-tix/internal/tix/backend"
	"github.com/theroymind/go-tix/internal/tix/starter"
	"github.com/theroymind/railyard-cli"
)

var initSpecification = cli.Specification{
	Options: []cli.Option{
		{Name: optionPrefix, Type: cli.OptionTypeString},
		{Name: optionBackend, Type: cli.OptionTypeString},
		{Name: optionDocs, Type: cli.OptionTypeString},
		{Name: optionPrivate, Type: cli.OptionTypeBoolean},
	},
}

func runInit(arguments []string, stdin io.Reader, stdout io.Writer) error {
	parsed, err := cli.Parse(arguments, initSpecification)
	if err != nil {
		return err
	}
	workingDirectory, err := os.Getwd()
	if err != nil {
		return err
	}
	directory := filepath.Join(workingDirectory, ticket.DirectoryName)
	if _, err := os.Stat(directory); err == nil {
		return backend.AlreadyInitialized(directory)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	var exclusion gitExclusion
	if parsed.IsEnabled(optionPrivate) {
		exclusion, err = findGitExclusion(workingDirectory)
		if err != nil {
			return err
		}
	}
	prefix, hasPrefix := parsed.String(optionPrefix)
	kindAnswer, hasKind := parsed.String(optionBackend)
	if !hasKind {
		kindAnswer = string(backend.KindVault)
	}
	if err := checkKind(kindAnswer); err != nil {
		return err
	}
	root, hasRoot := parsed.String(optionDocs)
	if !hasRoot {
		root = backend.DefaultVaultRoot
	}
	if err := checkDocsDirectory(root); err != nil {
		return err
	}
	if hasRoot && backend.Kind(kindAnswer) != backend.KindVault {
		return ErrDocsNeedsVault
	}
	config := configFor(prefix, backend.Kind(kindAnswer), root)
	if !hasPrefix {
		setup := newPrompter(stdin, stdout)
		config, err = askConfig(setup)
		if err != nil {
			return err
		}
	}
	configPath := backend.ConfigPath(directory)
	if err := backend.Validate(config, configPath); err != nil {
		return err
	}
	if exclusion.path != "" {
		if err := exclusion.add(excludedDirectories(config)); err != nil {
			return err
		}
	}
	if config.Vault != nil {
		if err := starter.WriteTemplates(filepath.Join(workingDirectory, config.Vault.Root)); err != nil {
			return err
		}
	}
	if err := os.Mkdir(directory, backend.DirectoryPermission); err != nil {
		return err
	}
	if err := backend.WriteConfig(directory, config); err != nil {
		return err
	}
	if hasPrefix {
		return nil
	}
	_, err = fmt.Fprintf(stdout, initializedMessage, configPath)
	return err
}

// gitExclusion is where tix init --private lists the directories git ignores in this clone alone: the info/exclude
// file of the repo's common git folder, and the path from the worktree's top to the working directory.
type gitExclusion struct {
	path   string
	prefix string
}

// findGitExclusion finds the exclude file and prefix for directory. Outside a git repo it fails with
// ErrPrivateNeedsGit.
func findGitExclusion(directory string) (gitExclusion, error) {
	commonDirectory, err := backend.GitCommonDirectory(directory)
	if err != nil {
		return gitExclusion{}, fmt.Errorf("%w: %w", ErrPrivateNeedsGit, err)
	}
	prefix, err := backend.GitPrefix(directory)
	if err != nil {
		return gitExclusion{}, fmt.Errorf("%w: %w", ErrPrivateNeedsGit, err)
	}
	return gitExclusion{path: filepath.Join(commonDirectory, "info", "exclude"), prefix: prefix}, nil
}

// excludedDirectories returns the directories init writes, relative to the working directory: .tix and, on the
// vault backend, the vault root.
func excludedDirectories(config backend.Config) []string {
	directories := []string{ticket.DirectoryName}
	if config.Vault != nil {
		directories = append(directories, config.Vault.Root)
	}
	return directories
}

// add appends to the exclude file a pattern for each directory, anchored at the worktree's top so it names that
// directory alone, skipping a pattern the file already holds as a line.
func (exclusion gitExclusion) add(directories []string) error {
	patterns := make([]string, 0, len(directories))
	for _, directory := range directories {
		patterns = append(patterns, "/"+exclusion.prefix+filepath.ToSlash(filepath.Clean(directory))+"/")
	}
	return excludeFromGit(exclusion.path, patterns)
}

// excludeFromGit appends to the exclude file each pattern it doesn't already hold as a line.
func excludeFromGit(excludePath string, patterns []string) error {
	existing, err := os.ReadFile(excludePath)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	held := make(map[string]bool)
	for _, line := range strings.Split(string(existing), "\n") {
		held[strings.TrimSpace(line)] = true
	}
	var addition strings.Builder
	if len(existing) > 0 && !strings.HasSuffix(string(existing), "\n") {
		addition.WriteString("\n")
	}
	added := false
	for _, pattern := range patterns {
		if held[pattern] {
			continue
		}
		held[pattern] = true
		addition.WriteString(pattern + "\n")
		added = true
	}
	if !added {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(excludePath), backend.DirectoryPermission); err != nil {
		return err
	}
	file, err := os.OpenFile(excludePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, backend.FilePermission)
	if err != nil {
		return err
	}
	_, err = file.WriteString(addition.String())
	return errors.Join(err, file.Close())
}
