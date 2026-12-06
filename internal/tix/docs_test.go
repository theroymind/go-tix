package tix_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/theroymind/go-tix/internal/tix/backend"
	"github.com/theroymind/railyard-cli"
)

func TestDocsLs(t *testing.T) {
	tests := []struct {
		name             string
		arguments        []string
		expectedExitCode cli.ExitCode
		expectedOutput   string
		mentions         []string
	}{
		{"Every doc is listed by id, type, status and title",
			[]string{"docs", "ls"}, cli.ExitCodeSuccess,
			"ID                                 TYPE      STATUS     TITLE\n" +
				"enemy-ai                           idea      open       Enemy AI: targeting, behaviour and planning\n" +
				"enemy-choice-is-a-weighted-argmax  decision  accepted   enemy-choice-is-a-weighted-argmax\n" +
				"enemy-goals                        spec      confirmed  Enemy goals\n" +
				"turn-order-is-a-wait-counter       decision  proposed   Turn order is a wait counter\n", nil},
		{"Type and status filter the list, like grep -l 'status: proposed' docs/decisions/*.md",
			[]string{"docs", "ls", "--type", "decision", "--status", "proposed"}, cli.ExitCodeSuccess,
			"ID                            TYPE      STATUS    TITLE\n" +
				"turn-order-is-a-wait-counter  decision  proposed  Turn order is a wait counter\n", nil},
		{"A status no doc has lists the header alone",
			[]string{"docs", "ls", "--status", "superseded"}, cli.ExitCodeSuccess, "ID  TYPE  STATUS  TITLE\n", nil},
		{"A status no doc type lists names the doc statuses",
			[]string{"docs", "ls", "--status", "bogus"}, cli.ExitCodeUsage, "",
			[]string{`--status "bogus" is invalid: expected a doc status (accepted, confirmed, deferred, open, proposed, superseded)`}},
		{"--type narrows the doc statuses to that type's",
			[]string{"docs", "ls", "--type", "idea", "--status", "proposed"}, cli.ExitCodeUsage, "",
			[]string{`--status "proposed" is invalid: expected a doc status (open)`}},
		{"ls --type with a doc type checks --status as docs ls does",
			[]string{"ls", "--type", "idea", "--status", "proposed"}, cli.ExitCodeUsage, "",
			[]string{`--status "proposed" is invalid: expected a doc status (open)`}},
		{"A type the profile doesn't define names the types it does",
			[]string{"docs", "ls", "--type", "task"}, cli.ExitCodeFailure, "", []string{`"task"`, `"decision", "idea", "spec"`}},
		{"docs alone is a usage error",
			[]string{"docs"}, cli.ExitCodeUsage, "", []string{"expected doc ls, doc show or doc add", "usage:"}},
		{"doc ls refuses an option of doc add",
			[]string{"doc", "ls", "-d", "x"}, cli.ExitCodeUsage, "", []string{"--description is not an option of doc ls"}},
		{"doc list refuses it as doc ls does",
			[]string{"docs", "list", "--set", "k=v"}, cli.ExitCodeUsage, "", []string{"--set is not an option of doc ls"}},
		{"doc add refuses --status, which it would drop",
			[]string{"doc", "add", "-t", "decision", "-s", "accepted", "X"}, cli.ExitCodeUsage, "", []string{"--status is not an option of doc add"}},
		{"doc show refuses --type",
			[]string{"doc", "show", "-t", "idea", "enemy-ai"}, cli.ExitCodeUsage, "", []string{"--type is not an option of doc show"}},
		{"doc ls takes no reference",
			[]string{"doc", "ls", "enemy-ai"}, cli.ExitCodeUsage, "", []string{"expected doc ls, which takes no reference"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := copyVault(t)

			exitCode, output := run(t, root, tt.arguments...)

			if exitCode != tt.expectedExitCode {
				t.Fatalf("exit code = %d, expected %d; output %q", exitCode, tt.expectedExitCode, output)
			}
			if tt.expectedOutput != "" && output != tt.expectedOutput {
				t.Errorf("output =\n%s\nexpected\n%s", output, tt.expectedOutput)
			}
			for _, mention := range tt.mentions {
				if !strings.Contains(output, mention) {
					t.Errorf("output %q does not mention %q", output, mention)
				}
			}
		})
	}
}

func TestDocsLsJSON(t *testing.T) {
	root := copyVault(t)

	exitCode, output := run(t, root, "docs", "ls", "--json", "--type", "idea")

	if exitCode != cli.ExitCodeSuccess {
		t.Fatalf("exit code = %d, output %q", exitCode, output)
	}
	var docs []backend.Doc
	if err := json.Unmarshal([]byte(output), &docs); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, output)
	}
	if len(docs) != 1 || docs[0].ID != "enemy-ai" || docs[0].Type != "idea" || docs[0].Path != filepath.Join("docs", "ideas", "enemy-ai.md") {
		t.Errorf("docs = %+v, expected the enemy-ai idea alone", docs)
	}
}

func TestDocShow(t *testing.T) {
	tests := []struct {
		name             string
		arguments        []string
		expectedExitCode cli.ExitCode
		isNote           bool
		mentions         []string
	}{
		{"The note is printed as it is", []string{"doc", "show", "enemy-ai"}, cli.ExitCodeSuccess, true, nil},
		{"A unique prefix resolves", []string{"doc", "show", "enemy-a"}, cli.ExitCodeSuccess, true, nil},
		{"JSON shows the doc", []string{"doc", "show", "--json", "enemy-ai"}, cli.ExitCodeSuccess, false,
			[]string{`"id": "enemy-ai"`, `"type": "idea"`, `"title": "Enemy AI: targeting, behaviour and planning"`, `"status": "open"`}},
		{"A ticket slug is no doc", []string{"doc", "show", "golem-guards"}, cli.ExitCodeFailure, false, []string{"no doc matches", `"golem-guards"`}},
		{"doc alone is a usage error", []string{"doc"}, cli.ExitCodeUsage, false, []string{"expected doc ls, doc show or doc add"}},
		{"doc show without a reference is a usage error", []string{"doc", "show"}, cli.ExitCodeUsage, false, []string{"expected doc show REF"}},
		{"A subcommand other than ls, show or add is a usage error", []string{"doc", "rm"}, cli.ExitCodeUsage, false, []string{"expected doc ls, doc show or doc add", `"rm"`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := copyVault(t)

			exitCode, output := run(t, root, tt.arguments...)

			if exitCode != tt.expectedExitCode {
				t.Fatalf("exit code = %d, expected %d; output %q", exitCode, tt.expectedExitCode, output)
			}
			if tt.isNote {
				if expected := readFile(t, filepath.Join(root, "docs", "ideas", "enemy-ai.md")); output != expected {
					t.Errorf("output =\n%s\nexpected the note\n%s", output, expected)
				}
			}
			for _, mention := range tt.mentions {
				if !strings.Contains(output, mention) {
					t.Errorf("output %q does not mention %q", output, mention)
				}
			}
		})
	}
}

func TestDocCommandsOnTheYAMLBackend(t *testing.T) {
	tests := []struct {
		name      string
		arguments []string
	}{
		{"docs ls", []string{"docs", "ls"}},
		{"doc show", []string{"doc", "show", yamlID}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root, _ := yamlRepository(t)

			exitCode, output := run(t, root, tt.arguments...)

			if exitCode != cli.ExitCodeFailure {
				t.Fatalf("exit code = %d, expected %d; output %q", exitCode, cli.ExitCodeFailure, output)
			}
			if !strings.Contains(output, backend.ErrNoDocs.Error()) {
				t.Errorf("output %q does not say the backend has no docs", output)
			}
		})
	}
}

func TestDocAdd(t *testing.T) {
	today := time.Now().Format(backend.DateLayout)
	const created = "docs/decisions/bosses-plan-with-goap.md"
	tests := []struct {
		name             string
		arguments        []string
		expectedExitCode cli.ExitCode
		expectedOutput   string
		writtenLines     []string
		mentions         []string
	}{
		{"A decision is created from its template with status proposed and today's date, and its id printed",
			[]string{"doc", "add", "--type", "decision", "Bosses plan with GOAP"}, cli.ExitCodeSuccess, "bosses-plan-with-goap\n",
			[]string{"type: decision\n", "status: proposed\n", "date: \"" + today + "\"\n"}, nil},
		{"docs add creates the doc as doc add does",
			[]string{"docs", "add", "--type", "decision", "Bosses plan with GOAP"}, cli.ExitCodeSuccess, "bosses-plan-with-goap\n",
			[]string{"type: decision\n", "status: proposed\n"}, nil},
		{"Each --set pair is written in the same note, a status and a list included",
			[]string{"doc", "add", "--type", "decision", "--set", "summary=Bosses plan their turns", "--set", "status=accepted",
				"--set", "tags=[ai, bosses]", "Bosses plan with GOAP"}, cli.ExitCodeSuccess, "bosses-plan-with-goap\n",
			[]string{"type: decision\n", "status: accepted\n", "summary: Bosses plan their turns\n", "tags: [ai, bosses]\n"}, nil},
		{"A --set status the type doesn't list exits 1 and writes nothing",
			[]string{"doc", "add", "--type", "decision", "--set", "status=bogus", "Bosses plan with GOAP"}, cli.ExitCodeFailure, "", nil,
			[]string{`"bogus"`, `"proposed", "accepted", "deferred", "superseded"`}},
		{"A --set of the type property exits 1 and writes nothing",
			[]string{"doc", "add", "--type", "decision", "--set", "type=idea", "Bosses plan with GOAP"}, cli.ExitCodeFailure, "", nil,
			[]string{"type"}},
		{"A --set without a separator is a usage error",
			[]string{"doc", "add", "--type", "decision", "--set", "summary", "Bosses plan with GOAP"}, cli.ExitCodeUsage, "", nil,
			[]string{`"summary"`}},
		{"An existing slug exits 1 and writes nothing",
			[]string{"doc", "add", "--type", "decision", "Turn order is a wait counter"}, cli.ExitCodeFailure, "", nil,
			[]string{`"turn-order-is-a-wait-counter"`, "is taken by"}},
		{"A type with no template exits 1 and writes nothing",
			[]string{"doc", "add", "--type", "idea", "Bosses"}, cli.ExitCodeFailure, "", nil, []string{`"idea"`, "has no template"}},
		{"A type outside the profile names the types in it",
			[]string{"doc", "add", "--type", "task", "Bosses"}, cli.ExitCodeFailure, "", nil, []string{`"task"`, `"decision", "idea", "spec"`}},
		{"A --description with no heading in the template to hold it exits 1 and writes nothing",
			[]string{"doc", "add", "--type", "decision", "--description", "Bosses plan their turns.", "Bosses plan with GOAP"},
			cli.ExitCodeFailure, "", nil, []string{"has no heading to hold a description"}},
		{"The type is required",
			[]string{"doc", "add", "Bosses"}, cli.ExitCodeUsage, "", nil, []string{"--type"}},
		{"The title is required",
			[]string{"doc", "add", "--type", "decision"}, cli.ExitCodeUsage, "", nil, []string{"expected doc add --type T TITLE"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := copyVault(t)
			before := snapshot(t, root)

			exitCode, output := run(t, root, tt.arguments...)

			if exitCode != tt.expectedExitCode {
				t.Fatalf("exit code = %d, expected %d; output %q", exitCode, tt.expectedExitCode, output)
			}
			if tt.expectedOutput != "" && output != tt.expectedOutput {
				t.Errorf("output = %q, expected %q", output, tt.expectedOutput)
			}
			for _, mention := range tt.mentions {
				if !strings.Contains(output, mention) {
					t.Errorf("output %q does not mention %q", output, mention)
				}
			}
			path := filepath.Join(root, created)
			if tt.writtenLines != nil {
				text, err := os.ReadFile(path)
				if err != nil {
					t.Fatalf("the decision was not written: %v", err)
				}
				for _, line := range tt.writtenLines {
					if !strings.Contains(string(text), line) {
						t.Errorf("note lacks %q:\n%s", line, text)
					}
				}
				before[path] = string(text)
			}
			if after := snapshot(t, root); !equalSnapshots(before, after) {
				t.Errorf("other notes changed:\n%s", snapshotDiff(before, after))
			}
		})
	}
}

func TestLsTypeTakesADocType(t *testing.T) {
	tests := []struct {
		name          string
		lsArguments   []string
		docsArguments []string
		listedDoc     string
	}{
		{"ls --type idea prints the rows docs ls --type idea prints",
			[]string{"ls", "--type", "idea"}, []string{"docs", "ls", "--type", "idea"}, "enemy-ai"},
		{"ls --type idea --json prints the JSON docs ls --type idea --json prints",
			[]string{"ls", "--type", "idea", "--json"}, []string{"docs", "ls", "--type", "idea", "--json"}, "enemy-ai"},
		{"ls --status filters docs as docs ls --status does",
			[]string{"ls", "--type", "decision", "--status", "proposed"},
			[]string{"docs", "ls", "--type", "decision", "--status", "proposed"}, "turn-order-is-a-wait-counter"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := copyVault(t)

			lsExitCode, lsOutput := run(t, root, tt.lsArguments...)
			docsExitCode, docsOutput := run(t, root, tt.docsArguments...)

			if lsExitCode != cli.ExitCodeSuccess || docsExitCode != cli.ExitCodeSuccess {
				t.Fatalf("exit codes = %d and %d; outputs %q and %q", lsExitCode, docsExitCode, lsOutput, docsOutput)
			}
			if !strings.Contains(lsOutput, tt.listedDoc) {
				t.Errorf("ls lacks the doc %q:\n%s", tt.listedDoc, lsOutput)
			}
			if lsOutput != docsOutput {
				t.Errorf("ls printed\n%s\ndocs ls printed\n%s", lsOutput, docsOutput)
			}
		})
	}
}

func TestAliasesPrintWhatTheirCommandPrints(t *testing.T) {
	tests := []struct {
		name      string
		alias     []string
		canonical []string
	}{
		{"docs ls is doc ls", []string{"docs", "ls"}, []string{"doc", "ls"}},
		{"doc list is doc ls", []string{"doc", "list", "--type", "idea"}, []string{"doc", "ls", "--type", "idea"}},
		{"docs show is doc show", []string{"docs", "show", "enemy-ai"}, []string{"doc", "show", "enemy-ai"}},
		{"ac list is ac ls", []string{"ac", "list", "weighted-step-choice"}, []string{"ac", "ls", "weighted-step-choice"}},
		{"ac list takes --open", []string{"ac", "list", "--open", "weighted-step-choice"}, []string{"ac", "ls", "--open", "weighted-step-choice"}},
		{"list -t idea is ls --type idea", []string{"list", "-t", "idea"}, []string{"ls", "--type", "idea"}},
		{"ls -s open -p REF is the long form", []string{"ls", "-s", "open", "-p", "first-fight"},
			[]string{"ls", "--status", "open", "--parent", "first-fight"}},
		{"ls -a -j is the long form", []string{"ls", "-a", "-j"}, []string{"ls", "--all", "--json"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := copyVault(t)

			aliasExitCode, aliasOutput := run(t, root, tt.alias...)
			canonicalExitCode, canonicalOutput := run(t, root, tt.canonical...)

			if aliasExitCode != cli.ExitCodeSuccess || canonicalExitCode != cli.ExitCodeSuccess {
				t.Fatalf("exit codes = %d and %d; outputs %q and %q", aliasExitCode, canonicalExitCode, aliasOutput, canonicalOutput)
			}
			if canonicalOutput == "" {
				t.Fatal("the command printed nothing")
			}
			if aliasOutput != canonicalOutput {
				t.Errorf("%v printed\n%s\n%v printed\n%s", tt.alias, aliasOutput, tt.canonical, canonicalOutput)
			}
		})
	}
}

func TestDocAddTakesShortFlags(t *testing.T) {
	root := t.TempDir()
	if exitCode, output := run(t, root, "init", "--prefix", "bs"); exitCode != cli.ExitCodeSuccess {
		t.Fatalf("tix init exit code = %d, output %q", exitCode, output)
	}
	description := "Bosses weigh every step before they take it."

	exitCode, output := run(t, root, "doc", "add", "-t", "idea", "-d", description, "Bosses plan ahead")
	if exitCode != cli.ExitCodeSuccess {
		t.Fatalf("exit code = %d, output %q", exitCode, output)
	}
	id := strings.TrimSpace(output)
	exitCode, output = run(t, root, "doc", "show", id)

	if exitCode != cli.ExitCodeSuccess {
		t.Fatalf("doc show exit code = %d, output %q", exitCode, output)
	}
	if !strings.Contains(output, "type: idea\n") || !strings.Contains(output, description) {
		t.Errorf("the doc lacks its type or description:\n%s", output)
	}
}

func TestLsWithADocTypeRejectsTicketOnlyOptions(t *testing.T) {
	tests := []struct {
		name      string
		arguments []string
		expected  string
	}{
		{"--tag", []string{"ls", "--type", "idea", "--tag", "ai"}, "--tag takes tickets only, not a doc type"},
		{"--parent", []string{"ls", "--type", "idea", "--parent", "first-fight"}, "--parent takes tickets only, not a doc type"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exitCode, output := run(t, copyVault(t), tt.arguments...)

			if exitCode != cli.ExitCodeUsage {
				t.Fatalf("exit code = %d, output %q", exitCode, output)
			}
			if !strings.Contains(output, tt.expected) {
				t.Errorf("output = %q, expected it to contain %q", output, tt.expected)
			}
		})
	}
}

func TestPlainLsListsNoDocs(t *testing.T) {
	exitCode, output := run(t, copyVault(t), "ls", "--all")

	if exitCode != cli.ExitCodeSuccess {
		t.Fatalf("exit code = %d, output %q", exitCode, output)
	}
	for _, doc := range []string{"enemy-ai", "enemy-goals", "turn-order-is-a-wait-counter"} {
		if strings.Contains(output, doc) {
			t.Errorf("ls lists the doc %q:\n%s", doc, output)
		}
	}
}
