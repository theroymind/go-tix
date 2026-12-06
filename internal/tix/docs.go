package tix

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/theroymind/go-tix/contracts/ticket"
	"github.com/theroymind/go-tix/internal/tix/backend"
	"github.com/theroymind/railyard-cli"
)

var docSpecification = cli.Specification{
	Options: []cli.Option{
		jsonOption,
		typeOption,
		statusOption,
		{Name: optionSet, Type: cli.OptionTypeString, IsMultiple: true},
		descriptionOption,
	},
	AllowsPositionals: true,
}

// listDocs prints the docs of docType, or of every type when it's "", keeping those with the --status given, as a
// table or as --json. A --status that none of the listed types lists is a usage error. doc ls and ls --type with a
// doc type both print through it.
func listDocs(stdout io.Writer, store backend.DocStore, docType string, parsed cli.Arguments) error {
	docs, err := store.ListDocs(docType)
	if err != nil {
		return err
	}
	if status, exists := parsed.String(optionStatus); exists {
		if err := checkDocStatus(store, docType, status); err != nil {
			return err
		}
		docs = withStatus(docs, status)
	}
	return writeDocs(stdout, docs, parsed.IsEnabled(optionJSON))
}

// runDoc dispatches on its first positional, since cli.Program has no nested commands; docs runs it too. doc ls
// (or list) lists the docs, doc show REF prints the doc's text, or the doc as JSON, and
// doc add --type T [--set KEY=VALUE]... [--description D] TITLE creates one from the type's template, with each pair
// set on it and D as its description, and prints its id.
func runDoc(arguments []string, _ io.Reader, stdout io.Writer) error {
	parsed, err := cli.Parse(arguments, docSpecification)
	if err != nil {
		return err
	}
	if len(parsed.Positionals) == 0 {
		return cli.NewUsageError(ErrExpectedDocSubcommand)
	}
	subcommand, rest := parsed.Positionals[0], parsed.Positionals[1:]
	if subcommand == subcommandList {
		subcommand = subcommandLs
	}
	if name, isGiven := firstGiven(parsed, docOptionsNotTaken[subcommand]...); isGiven {
		return cli.NewUsageError(fmt.Errorf("%s%s %w doc %s", longOptionStart, name, ErrOptionNotTaken, subcommand))
	}
	switch subcommand {
	case subcommandLs:
		if len(rest) != 0 {
			return cli.NewUsageError(ErrExpectedDocLs)
		}
		store, err := openDocStore()
		if err != nil {
			return err
		}
		docType, _ := parsed.String(optionType)
		return listDocs(stdout, store, docType, parsed)
	case subcommandShow:
		if len(rest) != 1 {
			return cli.NewUsageError(ErrExpectedDocShow)
		}
		return showDoc(stdout, rest[0], parsed.IsEnabled(optionJSON))
	case subcommandAdd:
		if len(rest) != 1 {
			return cli.NewUsageError(ErrExpectedDocAdd)
		}
		docType, err := parsed.RequiredString(optionType)
		if err != nil {
			return err
		}
		description, _ := parsed.String(optionDescription)
		return addDoc(stdout, docType, rest[0], parsed.Strings(optionSet), description)
	default:
		return expectedDocSubcommand(ErrExpectedDocSubcommand, subcommand)
	}
}

func showDoc(stdout io.Writer, reference string, isJSON bool) error {
	store, err := openDocStore()
	if err != nil {
		return err
	}
	id, err := store.ResolveDoc(reference)
	if err != nil {
		return err
	}
	return writeDoc(stdout, store, id, isJSON)
}

// writeDoc prints the doc's text as it is, or the doc as JSON.
func writeDoc(stdout io.Writer, store backend.DocStore, id string, isJSON bool) error {
	if isJSON {
		shown, err := store.ReadDoc(id)
		if err != nil {
			return err
		}
		return cli.WriteJSON(stdout, shown)
	}
	text, err := store.ReadDocText(id)
	if err != nil {
		return err
	}
	_, err = stdout.Write(text)
	return err
}

func addDoc(stdout io.Writer, docType, title string, pairs []string, description string) error {
	title, err := ticket.NormalizeTitle(title)
	if err != nil {
		return err
	}
	value := backend.Doc{Title: title, Properties: map[string]any{}}
	for _, pair := range pairs {
		set, err := parsePair(pair)
		if err != nil {
			return err
		}
		value.Properties[set.Field] = set.Value
	}
	store, err := openDocStore()
	if err != nil {
		return err
	}
	id, err := store.CreateDoc(docType, value, description)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(stdout, id)
	return err
}

// openDocStore opens the backend and fails with backend.ErrNoDocs when it holds no docs.
func openDocStore() (backend.DocStore, error) {
	store, err := openBackend()
	if err != nil {
		return nil, err
	}
	docStore, hasDocs := store.(backend.DocStore)
	if !hasDocs {
		return nil, backend.ErrNoDocs
	}
	return docStore, nil
}

// resolveAny returns the ticket or doc that reference names, and the function that applies changes to it.
func resolveAny(store backend.Backend, reference string) (string, func(id string, changes []backend.Change) error, error) {
	id, isDoc, err := resolveEither(store, reference)
	if err != nil {
		return "", nil, err
	}
	if isDoc {
		return id, store.(backend.DocStore).ApplyDoc, nil
	}
	return id, store.Apply, nil
}

// resolveEither returns the id that reference names and whether it's a doc. An exact id wins; a prefix must be
// unique across tickets and docs together, since the two share a namespace in a vault.
func resolveEither(store backend.Backend, reference string) (string, bool, error) {
	ticketID, ticketErr := store.Resolve(reference)
	docStore, hasDocs := store.(backend.DocStore)
	if !hasDocs || (ticketErr == nil && ticketID == reference) {
		return ticketID, false, ticketErr
	}
	docID, docErr := docStore.ResolveDoc(reference)
	switch {
	case docErr == nil && docID == reference:
		return docID, true, nil
	case ticketErr == nil && docErr == nil:
		return "", false, backend.Ambiguous(reference, []string{ticketID, docID})
	case ticketErr == nil && errors.Is(docErr, backend.ErrNoMatch):
		return ticketID, false, nil
	case docErr == nil && errors.Is(ticketErr, backend.ErrNoMatch):
		return docID, true, nil
	case ticketErr == nil || errors.Is(ticketErr, backend.ErrNoMatch) && !errors.Is(docErr, backend.ErrNoMatch):
		// One ticket beside several docs, or no ticket and several docs: the doc side's error says why.
		return "", false, docErr
	case errors.Is(ticketErr, backend.ErrNoMatch):
		return "", false, backend.NoNoteMatch(reference)
	default:
		return "", false, ticketErr
	}
}

// checkDocStatus rejects a status that no doc type listed, docType or every type when it's "", has. A type that lists
// no statuses lets its docs hold any, so then every status passes.
func checkDocStatus(store backend.DocStore, docType, status string) error {
	types := store.DocTypes()
	if docType != "" {
		types = []string{docType}
	}
	var statuses []string
	for _, listed := range types {
		typeStatuses := store.DocStatuses(listed)
		if len(typeStatuses) == 0 {
			return nil
		}
		statuses = append(statuses, typeStatuses...)
	}
	if slices.Contains(statuses, status) {
		return nil
	}
	choices := fmt.Sprintf(docStatusChoices, strings.Join(slices.Compact(slices.Sorted(slices.Values(statuses))), choicesSeparator))
	return cli.NewUsageError(fmt.Errorf("%s%s %q %w: expected %s", longOptionStart, optionStatus, status, ErrInvalidOption, choices))
}

func withStatus(docs []backend.Doc, status string) []backend.Doc {
	matching := []backend.Doc{}
	for _, doc := range docs {
		if doc.Status == status {
			matching = append(matching, doc)
		}
	}
	return matching
}

// writeDocs prints the docs as a JSON array when asked, and as an ID TYPE STATUS TITLE table otherwise.
func writeDocs(stdout io.Writer, docs []backend.Doc, isJSON bool) error {
	if isJSON {
		return cli.WriteJSON(stdout, docs)
	}
	table := tabwriter.NewWriter(stdout, tableMinimumWidth, tableTabWidth, tablePadding, tablePaddingCharacter, 0)
	if _, err := fmt.Fprintln(table, docTableHeader); err != nil {
		return err
	}
	for _, row := range docs {
		status := row.Status
		if status == "" {
			status = tableAbsent
		}
		if _, err := fmt.Fprintf(table, docTableRow, row.ID, row.Type, status, row.Title); err != nil {
			return err
		}
	}
	return table.Flush()
}

func expectedDocSubcommand(expected error, got string) error {
	return cli.NewUsageError(fmt.Errorf("%w, got %s", expected, strconv.Quote(got)))
}
