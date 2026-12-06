package tix_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/theroymind/railyard-cli"
)

func TestStartAndReviewOnTheStarterVault(t *testing.T) {
	tests := []struct {
		name     string
		command  string
		expected string
	}{
		{"start writes the in-progress note status", "start", "status: in-progress\n"},
		{"review writes the in-review note status", "review", "status: in-review\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			if exitCode, output := run(t, root, "init", "--prefix", "tx"); exitCode != cli.ExitCodeSuccess {
				t.Fatalf("init exit code = %d, output %q", exitCode, output)
			}
			exitCode, output := run(t, root, "add", "--type", "task", "Draw the map")
			if exitCode != cli.ExitCodeSuccess {
				t.Fatalf("add exit code = %d, output %q", exitCode, output)
			}
			id := strings.TrimSpace(output)
			_, pathOutput := run(t, root, "path", id)
			path := strings.TrimSpace(pathOutput)
			original := readFile(t, path)

			exitCode, output = run(t, root, tt.command, id)

			if exitCode != cli.ExitCodeSuccess {
				t.Fatalf("exit code = %d, output %q", exitCode, output)
			}
			expected := strings.Replace(original, "status: todo\n", tt.expected, 1)
			if actual := readFile(t, path); actual != expected {
				t.Errorf("note =\n%s\nexpected\n%s", actual, expected)
			}
		})
	}
}

func TestReviewRefusesAStatusTheVaultDoesNotMap(t *testing.T) {
	root := copyVault(t)
	path := filepath.Join(root, "docs", "tasks", "golem-guards.md")
	original := readFile(t, path)

	exitCode, output := run(t, root, "review", "golem-guards")

	if exitCode != cli.ExitCodeFailure {
		t.Fatalf("exit code = %d, output %q", exitCode, output)
	}
	if !strings.Contains(output, "in_review") {
		t.Errorf("output %q does not name the status", output)
	}
	if actual := readFile(t, path); actual != original {
		t.Errorf("note changed:\n%s", actual)
	}
}

func TestReviewOnYAML(t *testing.T) {
	root, path := yamlRepository(t)
	original := readFile(t, path)

	exitCode, output := run(t, root, "review", yamlID)

	if exitCode != cli.ExitCodeSuccess {
		t.Fatalf("exit code = %d, output %q", exitCode, output)
	}
	expected := strings.Replace(original, "status: open\n", "status: in_review\n", 1)
	actual := readFile(t, path)
	if updatedAtLine.ReplaceAllString(actual, "") != updatedAtLine.ReplaceAllString(expected, "") {
		t.Errorf("ticket =\n%s\nexpected only status and updated_at to change from\n%s", actual, original)
	}
}

func TestStartOnSeveralTickets(t *testing.T) {
	tests := []struct {
		name             string
		references       []string
		expectedExitCode cli.ExitCode
		expectedStatus   string
	}{
		{"start moves every ticket it names", []string{"draw-the-map", "load-the-tiles"}, cli.ExitCodeSuccess, "in-progress"},
		{"A reference that matches nothing changes none", []string{"draw-the-map", "load-the-tiles", "nope"}, cli.ExitCodeFailure, "todo"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			if exitCode, output := run(t, root, "init", "--prefix", "tx"); exitCode != cli.ExitCodeSuccess {
				t.Fatalf("init exit code = %d, output %q", exitCode, output)
			}
			for _, title := range []string{"Draw the map", "Load the tiles"} {
				if exitCode, output := run(t, root, "add", "--type", "task", title); exitCode != cli.ExitCodeSuccess {
					t.Fatalf("add exit code = %d, output %q", exitCode, output)
				}
			}

			exitCode, output := run(t, root, append([]string{"start"}, tt.references...)...)

			if exitCode != tt.expectedExitCode {
				t.Fatalf("exit code = %d, expected %d; output %q", exitCode, tt.expectedExitCode, output)
			}
			for _, id := range []string{"draw-the-map", "load-the-tiles"} {
				_, pathOutput := run(t, root, "path", id)
				if text := readFile(t, strings.TrimSpace(pathOutput)); !strings.Contains(text, "status: "+tt.expectedStatus+"\n") {
					t.Errorf("%s does not say status: %s", id, tt.expectedStatus)
				}
			}
		})
	}
}

func TestStatusOptionTakesTheVaultsNames(t *testing.T) {
	tests := []struct {
		name          string
		named         []string
		canonical     []string
		expectedCount int
	}{
		{"todo lists what open lists", []string{"ls", "--status", "todo"}, []string{"ls", "--status", "open"}, 4},
		{"active, a phase's name, lists what in_progress lists",
			[]string{"ls", "--status", "active"}, []string{"ls", "--status", "in_progress"}, 2},
		{"done, which both types map to completed, lists what completed lists",
			[]string{"ls", "--status", "done"}, []string{"ls", "--status", "completed"}, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := copyVault(t)

			namedExitCode, namedOutput := run(t, root, tt.named...)
			canonicalExitCode, canonicalOutput := run(t, root, tt.canonical...)

			if namedExitCode != cli.ExitCodeSuccess || canonicalExitCode != cli.ExitCodeSuccess {
				t.Fatalf("exit codes = %d and %d; outputs %q and %q", namedExitCode, canonicalExitCode, namedOutput, canonicalOutput)
			}
			if rows := strings.Count(namedOutput, "\n") - 1; rows != tt.expectedCount {
				t.Errorf("listed %d rows, expected %d:\n%s", rows, tt.expectedCount, namedOutput)
			}
			if namedOutput != canonicalOutput {
				t.Errorf("%v printed\n%s\n%v printed\n%s", tt.named, namedOutput, tt.canonical, canonicalOutput)
			}
		})
	}
}

func TestStatusOptionErrors(t *testing.T) {
	const canonical = "a ticket status (draft, open, in_progress, in_review, completed, canceled)"
	tests := []struct {
		name          string
		arguments     []string
		isAmbiguous   bool
		expectedError string
	}{
		{"An unknown status names the ticket statuses and the vault's names", []string{"ls", "--status", "bogus"}, false,
			`--status "bogus" is invalid: expected ` + canonical + " or a vault status (active, done, todo)"},
		{"--type narrows the vault's names to that type's", []string{"ls", "--type", "phase", "--status", "todo"}, false,
			`--status "todo" is invalid: expected ` + canonical + " or a vault status (active, done)"},
		{"A name two types map to different statuses names both", []string{"ls", "--status", "todo"}, true,
			`--status "todo" stands for more than one status: draft, open; give --type to pick one`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := copyVault(t)
			if tt.isAmbiguous {
				mapTodoToDraftInPhases(t, root)
			}

			exitCode, output := run(t, root, tt.arguments...)

			if exitCode != cli.ExitCodeUsage {
				t.Fatalf("exit code = %d, output %q", exitCode, output)
			}
			if !strings.Contains(output, tt.expectedError) {
				t.Errorf("output = %q, expected it to contain %q", output, tt.expectedError)
			}
		})
	}
}

func TestStatusOptionAmbiguityYieldsToType(t *testing.T) {
	root := copyVault(t)
	mapTodoToDraftInPhases(t, root)

	namedExitCode, namedOutput := run(t, root, "ls", "--type", "task", "--status", "todo")
	_, canonicalOutput := run(t, root, "ls", "--type", "task", "--status", "open")

	if namedExitCode != cli.ExitCodeSuccess {
		t.Fatalf("exit code = %d, output %q", namedExitCode, namedOutput)
	}
	if namedOutput != canonicalOutput {
		t.Errorf("--status todo printed\n%s\n--status open printed\n%s", namedOutput, canonicalOutput)
	}
}

func TestStatusOptionWithoutVaultNames(t *testing.T) {
	root, _ := yamlRepository(t)

	exitCode, output := run(t, root, "ls", "--status", "todo")

	if exitCode != cli.ExitCodeUsage {
		t.Fatalf("exit code = %d, output %q", exitCode, output)
	}
	expected := `--status "todo" is invalid: expected a ticket status (draft, open, in_progress, in_review, completed, canceled)` + "\n"
	if !strings.Contains(output, expected) {
		t.Errorf("output = %q, expected it to contain %q", output, expected)
	}
}

// mapTodoToDraftInPhases makes the vault's phases map todo to draft, while its tasks map todo to open.
func mapTodoToDraftInPhases(t *testing.T, root string) {
	t.Helper()
	path := filepath.Join(root, ".tix", "config.yml")
	const phaseStatus = "        active: in_progress\n"
	config := readFile(t, path)
	if !strings.Contains(config, phaseStatus) {
		t.Fatalf("config lacks %q", phaseStatus)
	}
	config = strings.Replace(config, phaseStatus, phaseStatus+"        todo: draft\n", 1)
	if err := os.WriteFile(path, []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
}
