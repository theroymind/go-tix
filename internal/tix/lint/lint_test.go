package lint_test

import (
	"reflect"
	"testing"

	"github.com/theroymind/go-tix/internal/tix/backend"
	"github.com/theroymind/go-tix/internal/tix/lint"
)

func TestCheck(t *testing.T) {
	clean := backend.LintNote{
		ID: "wait-counter", Path: "docs/decisions/wait-counter.md", Summary: "Turn order is a wait counter.",
		Headings: []string{"Wait counter", "Rejected"}, RequiredSections: []string{"Rejected"},
		Links: []string{"combat-loop", "tasks.base"},
	}
	targets := map[string]bool{"combat-loop": true, "tasks.base": true, "wait-counter": true}
	wording := backend.WordingRules{
		MinCriteria: 3, MaxCriteria: 4, MaxCriterionWords: 6, BannedWords: []string{"should", "etc", "as needed"},
	}
	withChange := func(change func(note *backend.LintNote)) backend.LintNote {
		note := clean
		change(&note)
		return note
	}
	tests := []struct {
		name          string
		note          backend.LintNote
		expectedRules []string
		expectedTexts []string
	}{
		{"A note with its sections, a summary and resolving links is clean", clean, nil, nil},
		{"A missing required section is named", withChange(func(note *backend.LintNote) { note.Headings = []string{"Wait counter"} }),
			[]string{lint.RuleSection}, []string{`missing the section "Rejected"`}},
		{"A section must match its heading exactly", withChange(func(note *backend.LintNote) { note.Headings = []string{"Rejected alternatives"} }),
			[]string{lint.RuleSection}, []string{`missing the section "Rejected"`}},
		{"Each missing section is its own finding", withChange(func(note *backend.LintNote) {
			note.RequiredSections = []string{"Acceptance criteria", "Verification"}
		}), []string{lint.RuleSection, lint.RuleSection}, []string{`missing the section "Acceptance criteria"`, `missing the section "Verification"`}},
		{"A type with no required sections needs none", withChange(func(note *backend.LintNote) {
			note.Headings, note.RequiredSections = nil, nil
		}), nil, nil},
		{"An empty summary is named", withChange(func(note *backend.LintNote) { note.Summary = "" }),
			[]string{lint.RuleSummary}, []string{"has no summary"}},
		{"A status the type maps is clean", withChange(func(note *backend.LintNote) {
			note.Status, note.Statuses = "accepted", []string{"accepted", "proposed"}
		}), nil, nil},
		{"A status the type doesn't map is named with the ones it does", withChange(func(note *backend.LintNote) {
			note.Status, note.Statuses = "superseded", []string{"accepted", "proposed"}
		}), []string{lint.RuleStatus}, []string{`status "superseded" is not one of "accepted", "proposed"`}},
		{"A type that lists no statuses takes any", withChange(func(note *backend.LintNote) { note.Status = "anything" }), nil, nil},
		{"A link to no note is named", withChange(func(note *backend.LintNote) { note.Links = []string{"combat-loop", "turn-order"} }),
			[]string{lint.RuleLink}, []string{"[[turn-order]] names no note or file in the vault"}},
		{"A section still holding its template's text is named", withChange(func(note *backend.LintNote) { note.TemplateSections = []string{"Rejected"} }),
			[]string{lint.RuleTemplate}, []string{`"Rejected" still holds the template's text`}},
		{"Findings come section, template, summary, status, link", withChange(func(note *backend.LintNote) {
			note.Headings, note.TemplateSections, note.Summary, note.Links = nil, []string{"Files"}, "", []string{"gone"}
			note.Status, note.Statuses = "", []string{"open"}
		}), []string{lint.RuleSection, lint.RuleTemplate, lint.RuleSummary, lint.RuleStatus, lint.RuleLink}, nil},
		{"Wording rules unset check nothing", withChange(func(note *backend.LintNote) {
			note.Description, note.Criteria = "It should work properly.", []string{"one two three four five six seven"}
		}), nil, nil},
		{"Criteria within the rules are clean", withChange(func(note *backend.LintNote) {
			note.Wording = wording
			note.Criteria = []string{"The counter starts at zero.", "`tix lint` names the note.", "Hand check: The map shows."}
		}), nil, nil},
		{"Too few criteria are named", withChange(func(note *backend.LintNote) {
			note.Wording, note.Criteria = wording, []string{"The counter starts at zero."}
		}), []string{lint.RuleCriteria}, []string{"holds 1 criteria, expected at least 3"}},
		{"Too many criteria are named", withChange(func(note *backend.LintNote) {
			note.Wording, note.Criteria = wording, []string{"A.", "B.", "C.", "D.", "E."}
		}), []string{lint.RuleCriteria}, []string{"holds 5 criteria, expected at most 4"}},
		{"A criterion over the word limit is named", withChange(func(note *backend.LintNote) {
			note.Wording, note.Criteria = wording, []string{"A.", "B.", "one two three four five six seven"}
		}), []string{lint.RuleLength}, []string{"criterion 3 runs 7 words, expected at most 6"}},
		{"Banned words are named whole, in any case, in the description then each criterion", withChange(func(note *backend.LintNote) {
			note.Wording = wording
			note.Description = "Retry As Needed. Shoulder the load."
			note.Criteria = []string{"A.", "It should, etc.", "C."}
		}), []string{lint.RuleWord, lint.RuleWord, lint.RuleWord},
			[]string{`the description uses "as needed"`, `criterion 2 uses "should"`, `criterion 2 uses "etc"`}},
		{"A banned word inside a code span doesn't count", withChange(func(note *backend.LintNote) {
			note.Wording, note.Description = wording, "Rename `should` to `must`."
			note.Criteria = []string{"A.", "B.", "C."}
		}), nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			findings := lint.Check(tt.note, targets)

			var rules, texts []string
			for _, found := range findings {
				if found.ID != tt.note.ID || found.Path != tt.note.Path {
					t.Errorf("finding names %s at %s, expected %s at %s", found.ID, found.Path, tt.note.ID, tt.note.Path)
				}
				rules = append(rules, found.Rule)
				texts = append(texts, found.Message)
			}
			if !reflect.DeepEqual(rules, tt.expectedRules) {
				t.Errorf("rules = %v, expected %v", rules, tt.expectedRules)
			}
			if tt.expectedTexts != nil && !reflect.DeepEqual(texts, tt.expectedTexts) {
				t.Errorf("messages = %q, expected %q", texts, tt.expectedTexts)
			}
		})
	}
}
