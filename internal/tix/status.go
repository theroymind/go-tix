package tix

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/theroymind/go-tix/contracts/ticket"
	"github.com/theroymind/go-tix/contracts/timestamp"
	"github.com/theroymind/go-tix/internal/tix/backend"
	"github.com/theroymind/railyard-cli"
)

var statusSpecification = cli.Specification{AllowsPositionals: true}

func runStart(arguments []string, _ io.Reader, _ io.Writer) error {
	return runSetStatus(arguments, ticket.StatusInProgress)
}

func runReview(arguments []string, _ io.Reader, _ io.Writer) error {
	return runSetStatus(arguments, ticket.StatusInReview)
}

// runSetStatus moves every ticket the arguments name to status, after resolving them all, so a reference that
// matches no ticket changes none. A vault writes the note status the ticket's mapping gives it, and refuses a status
// the mapping doesn't name.
func runSetStatus(arguments []string, status ticket.Status) error {
	parsed, err := cli.Parse(arguments, statusSpecification)
	if err != nil {
		return err
	}
	if len(parsed.Positionals) == 0 {
		return cli.NewUsageError(ErrExpectedTicketReferences)
	}
	store, err := openBackend()
	if err != nil {
		return err
	}
	ids, err := resolveAll(store, parsed.Positionals)
	if err != nil {
		return err
	}
	return setStatuses(store, ids, status)
}

// setStatuses moves each ticket to status in turn, stopping at the first that fails.
func setStatuses(store backend.Backend, ids []string, status ticket.Status) error {
	for _, id := range ids {
		if err := setStatus(store, id, status); err != nil {
			return err
		}
	}
	return nil
}

func setStatus(store backend.Backend, id string, status ticket.Status) error {
	return store.Apply(id, []backend.Change{
		backend.SetField{Field: ticket.FieldStatus, Value: status},
		backend.SetField{Field: ticket.FieldUpdatedAt, Value: timestamp.Format(time.Now())},
	})
}

// parseStatus returns the ticket status --status names, or "" when the option is absent. The value is a ticket
// status, or one of the project's own names for one when the backend has them, such as "todo" for open in a vault;
// a ticket status wins over a name spelled the same. With a ticketType, only that type's names count. A name that
// stands for two statuses is a usage error naming both.
func parseStatus(parsed cli.Arguments, store backend.Backend, ticketType ticket.Type) (ticket.Status, error) {
	value, exists := parsed.String(optionStatus)
	if !exists {
		return "", nil
	}
	if ticket.Status(value).IsValid() {
		return ticket.Status(value), nil
	}
	names := statusNames(store, ticketType)
	var matches []string
	for _, name := range names {
		if name.Name == value && !slices.Contains(matches, string(name.Status)) {
			matches = append(matches, string(name.Status))
		}
	}
	switch len(matches) {
	case 0:
		return "", cli.NewUsageError(fmt.Errorf("%s%s %q %w: expected %s", longOptionStart, optionStatus, value, ErrInvalidOption, statusChoicesOf(names)))
	case 1:
		return ticket.Status(matches[0]), nil
	default:
		return "", cli.NewUsageError(fmt.Errorf("%s%s %q %w: %s; %s", longOptionStart, optionStatus, value, ErrAmbiguousStatus, strings.Join(matches, typeChoicesSeparator), ambiguousStatusHint))
	}
}

// statusNames returns the project's own names for the ticket statuses of ticketType, or of every type when it's "",
// or none when the backend has no such names.
func statusNames(store backend.Backend, ticketType ticket.Type) []backend.StatusName {
	namer, hasNames := store.(backend.StatusNamer)
	if !hasNames {
		return nil
	}
	var names []backend.StatusName
	for _, name := range namer.StatusNames() {
		if ticketType == "" || name.Type == ticketType {
			names = append(names, name)
		}
	}
	return names
}

// statusChoicesOf lists the statuses a --status takes: the ticket statuses, then the project's own names, sorted,
// when it has them.
func statusChoicesOf(names []backend.StatusName) string {
	var statuses []string
	for _, status := range ticket.Statuses {
		statuses = append(statuses, string(status))
	}
	canonical := strings.Join(statuses, typeChoicesSeparator)
	if len(names) == 0 {
		return fmt.Sprintf(statusChoices, canonical)
	}
	var named []string
	for _, name := range names {
		named = append(named, name.Name)
	}
	named = slices.Compact(slices.Sorted(slices.Values(named)))
	return fmt.Sprintf(statusChoicesWithNames, canonical, strings.Join(named, typeChoicesSeparator))
}
