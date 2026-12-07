package tix

import (
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/theroymind/go-tix/contracts/ticket"
	"github.com/theroymind/go-tix/contracts/timestamp"
	"github.com/theroymind/go-tix/internal/tix/backend"
	"github.com/theroymind/railyard-cli"
)

var markSpecification = cli.Specification{
	Options:           []cli.Option{allOption},
	AllowsPositionals: true,
}

var criterionSpecification = cli.Specification{
	Options:           []cli.Option{{Name: optionOpen, Type: cli.OptionTypeBoolean}, {Name: optionForce, Type: cli.OptionTypeBoolean}},
	AllowsPositionals: true,
}

func runTick(arguments []string, _ io.Reader, _ io.Writer) error {
	return markCriteria(arguments, func(index int) backend.Change { return backend.CheckCriterion{Index: index} })
}

func runUntick(arguments []string, _ io.Reader, _ io.Writer) error {
	return markCriteria(arguments, func(index int) backend.Change { return backend.UncheckCriterion{Index: index} })
}

// markCriteria applies mark to each criterion number after the reference, or with --all to every criterion the
// ticket has, all in one write.
func markCriteria(arguments []string, mark func(index int) backend.Change) error {
	parsed, err := cli.Parse(arguments, markSpecification)
	if err != nil {
		return err
	}
	isAll := parsed.IsEnabled(optionAll)
	switch {
	case len(parsed.Positionals) == 0, len(parsed.Positionals) == 1 && !isAll:
		return cli.NewUsageError(ErrExpectedNumbers)
	case len(parsed.Positionals) > 1 && isAll:
		return cli.NewUsageError(ErrExpectedNumbersOrAll)
	}
	if isAll {
		return markAll(parsed.Positionals[0], mark)
	}
	changes := make([]backend.Change, 0, len(parsed.Positionals))
	for _, text := range parsed.Positionals[1:] {
		index, err := parseCriterionNumber(text)
		if err != nil {
			return err
		}
		changes = append(changes, mark(index))
	}
	return applyToReference(parsed.Positionals[0], changes)
}

// markAll applies mark to every criterion of the ticket the reference names, in one write. A ticket without
// criteria is left as it is.
func markAll(reference string, mark func(index int) backend.Change) error {
	store, err := openBackend()
	if err != nil {
		return err
	}
	id, err := store.Resolve(reference)
	if err != nil {
		return err
	}
	marked, err := store.Read(id)
	if err != nil {
		return err
	}
	if len(marked.Acceptance) == 0 {
		return nil
	}
	changes := make([]backend.Change, 0, len(marked.Acceptance)+1)
	for index := range marked.Acceptance {
		changes = append(changes, mark(index+1))
	}
	changes = append(changes, backend.SetField{Field: ticket.FieldUpdatedAt, Value: timestamp.Format(time.Now())})
	return store.Apply(id, changes)
}

// runAc dispatches on its first positional, since cli.Program has no nested commands: ac ls (or list) REF prints the
// criteria, or with --open only the unticked ones; ac set REF N TEXT replaces a criterion's text, ac add REF
// TEXT appends one, ac rm REF N... deletes some, and ac hand lists every open hand check.
func runAc(arguments []string, _ io.Reader, stdout io.Writer) error {
	parsed, err := cli.Parse(arguments, criterionSpecification)
	if err != nil {
		return err
	}
	if len(parsed.Positionals) == 0 {
		return cli.NewUsageError(ErrExpectedSubcommand)
	}
	subcommand, rest := parsed.Positionals[0], parsed.Positionals[1:]
	if subcommand == subcommandList {
		subcommand = subcommandLs
	}
	if subcommand != subcommandLs && parsed.IsEnabled(optionOpen) {
		return cli.NewUsageError(ErrOpenNeedsLs)
	}
	if subcommand != subcommandRm && parsed.IsEnabled(optionForce) {
		return cli.NewUsageError(ErrForceNeedsRm)
	}
	switch subcommand {
	case subcommandLs:
		if len(rest) != 1 {
			return cli.NewUsageError(ErrExpectedLsCriteria)
		}
		return listCriteria(stdout, rest[0], parsed.IsEnabled(optionOpen))
	case subcommandSet:
		if len(rest) != 3 {
			return cli.NewUsageError(ErrExpectedSetCriterion)
		}
		index, err := parseCriterionNumber(rest[1])
		if err != nil {
			return err
		}
		return applyToReference(rest[0], []backend.Change{backend.SetCriterion{Index: index, Text: rest[2]}})
	case subcommandAdd:
		if len(rest) != 2 {
			return cli.NewUsageError(ErrExpectedAddCriterion)
		}
		return applyToReference(rest[0], []backend.Change{backend.AddCriterion{Text: rest[1]}})
	case subcommandRm:
		if len(rest) < 2 {
			return cli.NewUsageError(ErrExpectedRmCriteria)
		}
		return removeCriteria(rest[0], rest[1:], parsed.IsEnabled(optionForce))
	case subcommandHand:
		if len(rest) != 0 {
			return cli.NewUsageError(ErrExpectedHand)
		}
		return listHandChecks(stdout)
	default:
		return cli.NewUsageError(fmt.Errorf("%w, got %s", ErrExpectedSubcommand, strconv.Quote(subcommand)))
	}
}

// removeCriteria deletes the criteria the numbers name, each number counted before any is deleted, in one write. It
// changes nothing when a number is past the last criterion, or, unless isForced, when none would be left.
func removeCriteria(reference string, numbers []string, isForced bool) error {
	indexes := make([]int, 0, len(numbers))
	for _, text := range numbers {
		index, err := parseCriterionNumber(text)
		if err != nil {
			return err
		}
		indexes = append(indexes, index)
	}
	// Deleting from the highest number down leaves each lower one where it was.
	slices.Sort(indexes)
	indexes = slices.Compact(indexes)
	slices.Reverse(indexes)
	store, err := openBackend()
	if err != nil {
		return err
	}
	id, err := store.Resolve(reference)
	if err != nil {
		return err
	}
	removed, err := store.Read(id)
	if err != nil {
		return err
	}
	if indexes[0] > len(removed.Acceptance) {
		return backend.NoCriterion(id, indexes[0])
	}
	if len(indexes) == len(removed.Acceptance) && !isForced {
		return fmt.Errorf("%s %w", id, ErrNoCriteriaLeft)
	}
	changes := make([]backend.Change, 0, len(indexes)+1)
	for _, index := range indexes {
		changes = append(changes, backend.RemoveCriterion{Index: index})
	}
	changes = append(changes, backend.SetField{Field: ticket.FieldUpdatedAt, Value: timestamp.Format(time.Now())})
	return store.Apply(id, changes)
}

// listCriteria prints each criterion of the ticket the reference names as N. [x] TEXT or N. [ ] TEXT, numbered as
// tick takes them, or with isOpenOnly only the unticked ones. A backend whose criteria carry no done state shows
// each unticked.
func listCriteria(stdout io.Writer, reference string, isOpenOnly bool) error {
	store, err := openBackend()
	if err != nil {
		return err
	}
	id, err := store.Resolve(reference)
	if err != nil {
		return err
	}
	listed, err := store.Read(id)
	if err != nil {
		return err
	}
	for index, criterion := range listed.Acceptance {
		line := openCriterion
		if criterion.Done {
			if isOpenOnly {
				continue
			}
			line = checkedCriterion
		}
		if _, err := fmt.Fprintf(stdout, line, index+1, criterion.Text); err != nil {
			return err
		}
	}
	return nil
}

// listHandChecks prints every unticked hand check on every ticket, resolved ones included, as ID N TEXT, so the
// human has one list to work through with tix tick ID N.
func listHandChecks(stdout io.Writer) error {
	store, err := openBackend()
	if err != nil {
		return err
	}
	tickets, err := store.List()
	if err != nil {
		return err
	}
	ticket.Sort(tickets)
	return writeOpenHandChecks(stdout, tickets)
}

// writeOpenHandChecks prints each ticket's unticked hand checks as ID N TEXT, N the number tick takes.
func writeOpenHandChecks(stdout io.Writer, tickets []ticket.Ticket) error {
	for _, value := range tickets {
		for index, criterion := range value.Acceptance {
			if criterion.Done || !isHandCheck(criterion) {
				continue
			}
			if _, err := fmt.Fprintf(stdout, openHandCheck, value.ID, index+1, criterion.Text); err != nil {
				return err
			}
		}
	}
	return nil
}

// isHandCheck reports whether only a human can check the criterion, which its text says by starting with the
// hand check marker.
func isHandCheck(criterion ticket.Criterion) bool {
	return strings.HasPrefix(criterion.Text, handCheckMarker)
}

// parseCriterionNumber reads the 1-based number tix show prints. Whether the ticket has that many criteria is the
// backend's to say.
func parseCriterionNumber(text string) (int, error) {
	index, err := strconv.Atoi(text)
	if err != nil || index < 1 {
		return 0, cli.NewUsageError(fmt.Errorf("%s %w", strconv.Quote(text), ErrInvalidNumber))
	}
	return index, nil
}

// applyToReference applies the changes and updated_at to the ticket the reference names.
func applyToReference(reference string, changes []backend.Change) error {
	store, err := openBackend()
	if err != nil {
		return err
	}
	id, err := store.Resolve(reference)
	if err != nil {
		return err
	}
	changes = append(changes, backend.SetField{Field: ticket.FieldUpdatedAt, Value: timestamp.Format(time.Now())})
	return store.Apply(id, changes)
}
