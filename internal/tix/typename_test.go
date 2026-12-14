package tix_test

import (
	"strings"
	"testing"

	"github.com/theroymind/railyard-cli"
)

func TestTypeOptionTakesTheProjectsOwnNames(t *testing.T) {
	tests := []struct {
		name             string
		arguments        []string
		expectedExitCode cli.ExitCode
		expectedRows     []string
		expectedError    string
	}{
		{"ls --type phase lists the epics", []string{"ls", "--type", "phase", "--all"}, cli.ExitCodeSuccess,
			[]string{"enemy-puzzle", "first-fight"}, ""},
		{"ls --type epic still works", []string{"ls", "--type", "epic", "--all"}, cli.ExitCodeSuccess,
			[]string{"enemy-puzzle", "first-fight"}, ""},
		{"ready --type task takes the shared name", []string{"ready", "--type", "task"}, cli.ExitCodeSuccess,
			[]string{"weighted-step-choice"}, ""},
		{"ls names an unknown type's choices in the vault's names, doc types too", []string{"ls", "--type", "milestone"},
			cli.ExitCodeUsage, nil,
			`--type "milestone" is invalid: expected a ticket type (phase, task) or a doc type (decision, idea, spec)`},
		{"ready names only the ticket types, in the vault's names", []string{"ready", "--type", "milestone"},
			cli.ExitCodeUsage, nil, `--type "milestone" is invalid: expected phase, task` + "\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exitCode, output := run(t, copyVault(t), tt.arguments...)

			if exitCode != tt.expectedExitCode {
				t.Fatalf("exit code = %d, expected %d; output %q", exitCode, tt.expectedExitCode, output)
			}
			if tt.expectedError != "" && !strings.Contains(output, tt.expectedError) {
				t.Errorf("output = %q, expected it to contain %q", output, tt.expectedError)
			}
			for _, row := range tt.expectedRows {
				if !strings.Contains(output, row+" ") {
					t.Errorf("output lacks the row %q:\n%s", row, output)
				}
			}
			lines := strings.Count(output, "\n") - 1
			if tt.expectedError == "" && lines != len(tt.expectedRows) {
				t.Errorf("output has %d rows, expected %d:\n%s", lines, len(tt.expectedRows), output)
			}
		})
	}
}

func TestTypeOptionWithoutProjectNames(t *testing.T) {
	root, _ := yamlRepository(t)

	exitCode, output := run(t, root, "ls", "--type", "phase")

	if exitCode != cli.ExitCodeUsage {
		t.Fatalf("exit code = %d, output %q", exitCode, output)
	}
	if expected := `--type "phase" is invalid: expected epic, feature, task`; !strings.Contains(output, expected) {
		t.Errorf("output = %q, expected it to contain %q", output, expected)
	}
}

func TestYAMLFeatureNames(t *testing.T) {
	for _, name := range []string{"feature", "story"} {
		t.Run(name, func(t *testing.T) {
			root, _ := yamlRepository(t)
			code, out := run(t, root, "add", "--type", name, "Example feature")
			if code != cli.ExitCodeSuccess {
				t.Fatal(out)
			}
			id := strings.TrimSpace(out)
			code, out = run(t, root, "ls", "--type", "feature", "--json")
			if code != cli.ExitCodeSuccess || !strings.Contains(out, id) || strings.Contains(out, "story") {
				t.Fatalf("ls: %s", out)
			}
		})
	}
}
