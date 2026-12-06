package tix_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/theroymind/railyard-cli"
)

func TestBody(t *testing.T) {
	const frontmatter = "---\ntype: decision\nstatus: proposed\ndecided_by:\ndate: \"2026-10-30\"\ntasks: []\n---\n"
	const body = "# Turns\n\nA wait counter.\n"
	tests := []struct {
		name             string
		arguments        []string
		stdin            string
		expectedExitCode cli.ExitCode
		expectedNote     string
		mentions         []string
	}{
		{"Stdin replaces the text after the frontmatter",
			[]string{"body", "turn-order-is-a-wait-counter"}, body, cli.ExitCodeSuccess, frontmatter + "\n" + body, nil},
		{"--file replaces it with the file's text, ignoring stdin",
			[]string{"body", "turn-order-is-a-wait-counter", "--file", "body.md"}, "ignored", cli.ExitCodeSuccess,
			frontmatter + "\n" + body, nil},
		{"Empty text is refused and the note is left as it was",
			[]string{"body", "turn-order-is-a-wait-counter"}, "\n\n", cli.ExitCodeFailure, "", []string{"body text is empty"}},
		{"A missing reference is a usage error",
			[]string{"body"}, body, cli.ExitCodeUsage, "", []string{"expected exactly one reference"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := copyVault(t)
			path := filepath.Join(root, "docs", "decisions", "turn-order-is-a-wait-counter.md")
			original := readFile(t, path)
			if err := os.WriteFile(filepath.Join(root, "body.md"), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}

			exitCode, output := runWithStdin(t, root, tt.stdin, tt.arguments...)

			if exitCode != tt.expectedExitCode {
				t.Fatalf("exit code = %d, expected %d; output %q", exitCode, tt.expectedExitCode, output)
			}
			for _, mention := range tt.mentions {
				if !strings.Contains(output, mention) {
					t.Errorf("output %q does not mention %q", output, mention)
				}
			}
			expected := tt.expectedNote
			if expected == "" {
				expected = original
			}
			if actual := readFile(t, path); actual != expected {
				t.Errorf("note =\n%s\nexpected\n%s", actual, expected)
			}
		})
	}
}

func TestBodyOnYAMLIsUnsupported(t *testing.T) {
	root, path := yamlRepository(t)
	original := readFile(t, path)

	exitCode, output := runWithStdin(t, root, "New text.\n", "body", yamlID)

	if exitCode != cli.ExitCodeFailure || !strings.Contains(output, "not supported") {
		t.Errorf("exit code = %d, output %q; expected a failure saying it's not supported", exitCode, output)
	}
	if actual := readFile(t, path); actual != original {
		t.Errorf("ticket =\n%s\nexpected it unchanged", actual)
	}
}
