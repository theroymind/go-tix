package tix

import (
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"time"

	"github.com/theroymind/go-tix/contracts/ticket"
	"github.com/theroymind/go-tix/contracts/timestamp"
	"github.com/theroymind/go-tix/contracts/validation"
	"github.com/theroymind/go-tix/internal/tix/backend"
	"github.com/theroymind/railyard-cli"
)

var addSpecification = cli.Specification{
	Options: []cli.Option{
		{Name: optionType, Short: shortType, Type: cli.OptionTypeString},
		{Name: optionPriority, Type: cli.OptionTypeString},
		{Name: optionTag, Type: cli.OptionTypeString, IsMultiple: true},
		{Name: optionAcceptance, Type: cli.OptionTypeString, IsMultiple: true},
		{Name: optionDescription, Short: shortDescription, Type: cli.OptionTypeString},
		{Name: optionDraft, Type: cli.OptionTypeBoolean},
		{Name: optionParent, Short: shortParent, Type: cli.OptionTypeString},
		{Name: optionDependency, Type: cli.OptionTypeString, IsMultiple: true},
		{Name: optionExternalID, Type: cli.OptionTypeString},
		{Name: optionExternalURL, Type: cli.OptionTypeString},
		{Name: optionFile, Type: cli.OptionTypeString, IsMultiple: true},
		{Name: optionSet, Type: cli.OptionTypeString, IsMultiple: true},
	},
	AllowsPositionals: true,
}

var integerExpression = regexp.MustCompile(integerPattern)

func parsePriority(parsed cli.Arguments) (ticket.Priority, error) {
	value, exists := parsed.String(optionPriority)
	if !exists {
		return ticket.PriorityDefault, nil
	}
	return parsePriorityText(value)
}

// parsePriorityText reads a priority written as a base-10 integer.
func parsePriorityText(value string) (ticket.Priority, error) {
	if !integerExpression.MatchString(value) {
		return 0, invalidPriority(value)
	}
	priority, err := strconv.Atoi(value)
	if err != nil {
		return 0, invalidPriority(value)
	}
	return ticket.Priority(priority), nil
}

func invalidPriority(value string) error {
	var problems validation.Errors
	problems.Add(ticket.FieldPriority, problemPriority+strconv.Quote(value))
	return problems
}

func runAdd(arguments []string, _ io.Reader, stdout io.Writer) error {
	parsed, err := cli.Parse(arguments, addSpecification)
	if err != nil {
		return err
	}
	if len(parsed.Positionals) != 1 {
		return cli.NewUsageError(ErrExpectedOneTitle)
	}
	typeName, err := parsed.RequiredString(optionType)
	if err != nil {
		return err
	}
	title, err := ticket.NormalizeTitle(parsed.Positionals[0])
	if err != nil {
		return err
	}
	extras, err := parsePairs(parsed.Strings(optionSet))
	if err != nil {
		return err
	}
	store, err := openBackend()
	if err != nil {
		return err
	}
	if files := parsed.Strings(optionFile); len(files) > 0 {
		if lister, isLister := store.(backend.FileLister); !isLister || !lister.ListsFiles() {
			return fmt.Errorf("%s%s %w", longOptionStart, optionFile, ErrNoFilesSection)
		}
		extras = append([]backend.Change{backend.SetFiles{Paths: files}}, extras...)
	}
	ticketType, err := resolveType(typeName, store, nil)
	if err != nil {
		return err
	}
	parent, err := resolveParent(store, parsed)
	if err != nil {
		return err
	}
	dependencies, err := resolveAll(store, parsed.Strings(optionDependency))
	if err != nil {
		return err
	}
	priority, err := parsePriority(parsed)
	if err != nil {
		return err
	}
	status := ticket.StatusOpen
	if parsed.IsEnabled(optionDraft) {
		status = ticket.StatusDraft
	}
	description, _ := parsed.String(optionDescription)
	externalID, _ := parsed.String(optionExternalID)
	externalURL, _ := parsed.String(optionExternalURL)
	now := timestamp.Format(time.Now())
	created := ticket.Ticket{
		Title:        title,
		Type:         ticketType,
		Status:       status,
		Priority:     &priority,
		Tags:         parsed.Strings(optionTag),
		Dependencies: dependencies,
		Parent:       parent,
		ExternalID:   externalID,
		ExternalURL:  externalURL,
		Description:  description,
		Acceptance:   ticket.NewCriteria(parsed.Strings(optionAcceptance)),
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	id, err := store.Create(created)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(stdout, id); err != nil {
		return err
	}
	if len(parsed.Strings(optionFile)) == 0 && len(parsed.Strings(optionSet)) == 0 {
		return nil
	}
	// The files and pairs go in one write after the ticket exists, as tix set would write them.
	if err := store.Apply(id, extras); err != nil {
		return fmt.Errorf("%s %w, but %w", id, ErrCreated, err)
	}
	return nil
}

// resolveParent resolves the --parent reference, or returns "" when there is none.
func resolveParent(store backend.Backend, parsed cli.Arguments) (string, error) {
	reference, exists := parsed.String(optionParent)
	if !exists {
		return "", nil
	}
	return store.Resolve(reference)
}

// resolveAll resolves each reference to an id, keeping the first occurrence of each id in order, and fails on the
// first reference that matches no ticket or several.
func resolveAll(store backend.Backend, references []string) ([]string, error) {
	var ids []string
	for _, reference := range references {
		id, err := store.Resolve(reference)
		if err != nil {
			return nil, err
		}
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	return ids, nil
}
