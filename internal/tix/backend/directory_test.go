package backend

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/theroymind/go-tix/contracts/ticket"
	"github.com/theroymind/go-tix/internal/tix/gittest"
)

func TestFindDirectory(t *testing.T) {
	tests := []struct {
		name          string
		setUp         func(t *testing.T, root string) (start, expected string)
		expectedError error
	}{
		{"Finds .tix in the start directory", func(t *testing.T, root string) (string, string) {
			tixDirectory := filepath.Join(root, ticket.DirectoryName)
			makeDirectory(t, tixDirectory)
			return root, tixDirectory
		}, nil},
		{"Walks up to the nearest ancestor with .tix", func(t *testing.T, root string) (string, string) {
			project := filepath.Join(root, "project")
			nested := filepath.Join(project, "src", "deep")
			makeDirectory(t, filepath.Join(root, ticket.DirectoryName))
			makeDirectory(t, filepath.Join(project, ticket.DirectoryName))
			makeDirectory(t, nested)
			return nested, filepath.Join(project, ticket.DirectoryName)
		}, nil},
		{"Ignores a .tix that is a file", func(t *testing.T, root string) (string, string) {
			nested := filepath.Join(root, "nested")
			makeDirectory(t, nested)
			writeFile(t, filepath.Join(nested, ticket.DirectoryName), nil)
			makeDirectory(t, filepath.Join(root, ticket.DirectoryName))
			return nested, filepath.Join(root, ticket.DirectoryName)
		}, nil},
		{"Fails when no ancestor has .tix", func(t *testing.T, root string) (string, string) {
			return root, ""
		}, ErrNotInRepository},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start, expected := tt.setUp(t, t.TempDir())

			got, err := FindDirectory(start)

			if !errors.Is(err, tt.expectedError) {
				t.Fatalf("FindDirectory(%q) error = %v, want %v", start, err, tt.expectedError)
			}
			if got != expected {
				t.Errorf("FindDirectory(%q) = %q, want %q", start, got, expected)
			}
		})
	}
}

func TestFindDirectoryInGitWorktrees(t *testing.T) {
	tests := []struct {
		name          string
		setUp         func(t *testing.T, first, linked string) (start, expected string)
		expectedError error
	}{
		{"A linked worktree without .tix uses the first worktree's", func(t *testing.T, first, linked string) (string, string) {
			makeDirectory(t, filepath.Join(first, ticket.DirectoryName))
			return linked, filepath.Join(first, ticket.DirectoryName)
		}, nil},
		{"A subfolder of a linked worktree uses the first worktree's", func(t *testing.T, first, linked string) (string, string) {
			makeDirectory(t, filepath.Join(first, ticket.DirectoryName))
			nested := filepath.Join(linked, "src", "deep")
			makeDirectory(t, nested)
			return nested, filepath.Join(first, ticket.DirectoryName)
		}, nil},
		{"A .tix found by the walk up wins over the first worktree's", func(t *testing.T, first, linked string) (string, string) {
			makeDirectory(t, filepath.Join(first, ticket.DirectoryName))
			makeDirectory(t, filepath.Join(linked, ticket.DirectoryName))
			nested := filepath.Join(linked, "src")
			makeDirectory(t, nested)
			return nested, filepath.Join(linked, ticket.DirectoryName)
		}, nil},
		{"Fails when the first worktree has no .tix either", func(t *testing.T, first, linked string) (string, string) {
			return linked, ""
		}, ErrNotInRepository},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			first, linked := gittest.Worktrees(t)
			start, expected := tt.setUp(t, first, linked)

			got, err := FindDirectory(start)

			if !errors.Is(err, tt.expectedError) {
				t.Fatalf("FindDirectory(%q) error = %v, want %v", start, err, tt.expectedError)
			}
			if got != expected {
				t.Errorf("FindDirectory(%q) = %q, want %q", start, got, expected)
			}
		})
	}
}

func makeDirectory(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, DirectoryPermission); err != nil {
		t.Fatal(err)
	}
}

func writeFile(t *testing.T, path string, contents []byte) {
	t.Helper()
	if err := os.WriteFile(path, contents, FilePermission); err != nil {
		t.Fatal(err)
	}
}
