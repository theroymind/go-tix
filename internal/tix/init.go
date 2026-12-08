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
	var excludePath string
	if parsed.IsEnabled(optionPrivate) {
		excludePath, err = gitExcludePath(workingDirectory)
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
	if excludePath != "" {
		patterns := []string{ticket.DirectoryName + "/"}
		if config.Vault != nil {
			patterns = append(patterns, filepath.ToSlash(filepath.Clean(config.Vault.Root))+"/")
		}
		if err := excludeFromGit(excludePath, patterns); err != nil {
			return err
		}
	}
	if hasPrefix {
		return nil
	}
	_, err = fmt.Fprintf(stdout, initializedMessage, configPath)
	return err
}

// gitExcludePath returns the path of the info/exclude file in the common git folder of the repo holding directory,
// the file that lists what git ignores in this clone alone.
func gitExcludePath(directory string) (string, error) {
	output, err := cli.RunChildIn(directory, gitExecutable, commonDirectoryArguments, nil)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrPrivateNeedsGit, err)
	}
	commonDirectory := strings.TrimSpace(string(output))
	if !filepath.IsAbs(commonDirectory) {
		commonDirectory = filepath.Join(directory, commonDirectory)
	}
	return filepath.Join(commonDirectory, "info", "exclude"), nil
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
	file, err := os.OpenFile(excludePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = file.WriteString(addition.String())
	return errors.Join(err, file.Close())
}
