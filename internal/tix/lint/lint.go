// Package lint provides the checks tix lint runs on a vault's notes: the sections a note's type requires, sections
// rewritten from their template, a summary, a status the type maps, links that resolve, and the wording rules the
// profile sets for the type.
package lint

import (
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/theroymind/go-tix/internal/tix/backend"
)

// Rule names, in the order Check applies them.
const (
	RuleSection  = "section"
	RuleTemplate = "template"
	RuleSummary  = "summary"
	RuleStatus   = "status"
	RuleLink     = "link"
	RuleCriteria = "criteria"
	RuleLength   = "length"
	RuleWord     = "word"
)

const (
	messageMissingSection  = "missing the section "
	messageTemplateText    = " still holds the template's text"
	messageEmptySummary    = "has no summary"
	messageStatusPrefix    = "status "
	messageStatusInfix     = " is not one of "
	messageLinkPrefix      = "[["
	messageLinkSuffix      = "]] names no note or file in the vault"
	messageHolds           = "holds "
	messageCriteriaAtLeast = " criteria, expected at least "
	messageCriteriaAtMost  = " criteria, expected at most "
	messageCriterion       = "criterion "
	messageRuns            = " runs "
	messageWordsAtMost     = " words, expected at most "
	messageDescription     = "the description"
	messageUses            = " uses "
	codeSpanMarker         = "`"
	wordSeparator          = " "
	listSeparator          = ", "
)

// Finding is one rule a note breaks.
type Finding struct {
	ID      string
	Path    string
	Rule    string
	Message string
}

// Check returns every rule the note breaks: each required section it lacks, each section still holding its
// template's text, an empty summary, a status its type doesn't map, each link that names none of targets, then
// each wording rule, in that order.
func Check(note backend.LintNote, targets map[string]bool) []Finding {
	var findings []Finding
	for _, heading := range note.RequiredSections {
		if !slices.Contains(note.Headings, heading) {
			findings = append(findings, finding(note, RuleSection, messageMissingSection+strconv.Quote(heading)))
		}
	}
	for _, heading := range note.TemplateSections {
		findings = append(findings, finding(note, RuleTemplate, strconv.Quote(heading)+messageTemplateText))
	}
	if note.Summary == "" {
		findings = append(findings, finding(note, RuleSummary, messageEmptySummary))
	}
	if len(note.Statuses) > 0 && !slices.Contains(note.Statuses, note.Status) {
		findings = append(findings, finding(note, RuleStatus, statusMessage(note.Status, note.Statuses)))
	}
	for _, link := range note.Links {
		if !targets[link] {
			findings = append(findings, finding(note, RuleLink, messageLinkPrefix+link+messageLinkSuffix))
		}
	}
	return append(findings, checkWording(note)...)
}

// checkWording returns each wording rule the note breaks: too few or too many criteria, each criterion over the
// word limit, then each banned word or phrase the description or a criterion uses.
func checkWording(note backend.LintNote) []Finding {
	var findings []Finding
	rules := note.Wording
	count := len(note.Criteria)
	if rules.MinCriteria > 0 && count < rules.MinCriteria {
		findings = append(findings, finding(note, RuleCriteria,
			messageHolds+strconv.Itoa(count)+messageCriteriaAtLeast+strconv.Itoa(rules.MinCriteria)))
	}
	if rules.MaxCriteria > 0 && count > rules.MaxCriteria {
		findings = append(findings, finding(note, RuleCriteria,
			messageHolds+strconv.Itoa(count)+messageCriteriaAtMost+strconv.Itoa(rules.MaxCriteria)))
	}
	if rules.MaxCriterionWords > 0 {
		for index, criterion := range note.Criteria {
			if words := len(strings.Fields(criterion)); words > rules.MaxCriterionWords {
				findings = append(findings, finding(note, RuleLength, messageCriterion+strconv.Itoa(index+1)+
					messageRuns+strconv.Itoa(words)+messageWordsAtMost+strconv.Itoa(rules.MaxCriterionWords)))
			}
		}
	}
	for _, banned := range bannedIn(note.Description, rules.BannedWords) {
		findings = append(findings, finding(note, RuleWord, messageDescription+messageUses+strconv.Quote(banned)))
	}
	for index, criterion := range note.Criteria {
		for _, banned := range bannedIn(criterion, rules.BannedWords) {
			findings = append(findings, finding(note, RuleWord,
				messageCriterion+strconv.Itoa(index+1)+messageUses+strconv.Quote(banned)))
		}
	}
	return findings
}

// bannedIn returns each of banned that text uses as whole words, in any case, outside code spans, in banned's order.
func bannedIn(text string, banned []string) []string {
	if len(banned) == 0 || text == "" {
		return nil
	}
	padded := wordSeparator + strings.Join(words(withoutCodeSpans(text)), wordSeparator) + wordSeparator
	var used []string
	for _, phrase := range banned {
		if strings.Contains(padded, wordSeparator+strings.Join(words(phrase), wordSeparator)+wordSeparator) {
			used = append(used, phrase)
		}
	}
	return used
}

// words splits text into its lowercase words: runs of letters, digits and apostrophes.
func words(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '\''
	})
}

// withoutCodeSpans drops every `code span` from text, so a banned word that names code doesn't count.
func withoutCodeSpans(text string) string {
	parts := strings.Split(text, codeSpanMarker)
	var prose []string
	for index, part := range parts {
		if index%2 == 0 {
			prose = append(prose, part)
		}
	}
	return strings.Join(prose, wordSeparator)
}

func statusMessage(status string, statuses []string) string {
	quoted := make([]string, len(statuses))
	for index, name := range statuses {
		quoted[index] = strconv.Quote(name)
	}
	return messageStatusPrefix + strconv.Quote(status) + messageStatusInfix + strings.Join(quoted, listSeparator)
}

func finding(note backend.LintNote, rule, message string) Finding {
	return Finding{ID: note.ID, Path: note.Path, Rule: rule, Message: message}
}
