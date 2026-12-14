package tix

import (
	"fmt"
	"io"
	"slices"

	"github.com/theroymind/go-tix/contracts/ticket"
	"github.com/theroymind/go-tix/internal/tix/backend"
	"github.com/theroymind/railyard-cli"
)

var lsSpecification = cli.Specification{
	Options: []cli.Option{
		statusOption,
		typeOption,
		{Name: optionTag, Type: cli.OptionTypeString},
		parentOption,
		allOption,
		jsonOption,
	},
}

func runLs(arguments []string, _ io.Reader, stdout io.Writer) error {
	parsed, err := cli.Parse(arguments, lsSpecification)
	if err != nil {
		return err
	}
	store, err := openBackend()
	if err != nil {
		return err
	}
	docTypes := docTypes(store)
	if docType, exists := parsed.String(optionType); exists && slices.Contains(docTypes, docType) {
		return lsDocs(stdout, store.(backend.DocStore), docType, parsed)
	}
	tag, _ := parsed.String(optionTag)
	ticketType, err := parseType(parsed, store, docTypes)
	if err != nil {
		return err
	}
	status, err := parseStatus(parsed, store, ticketType)
	if err != nil {
		return err
	}
	var parent string
	if reference, exists := parsed.String(optionParent); exists {
		if parent, err = store.Resolve(reference); err != nil {
			return err
		}
	}
	tickets, err := store.List()
	if err != nil {
		return err
	}
	listed := filter{
		status:           status,
		ticketType:       ticketType,
		tag:              tag,
		parent:           parent,
		includesResolved: parsed.IsEnabled(optionAll),
	}.apply(tickets)
	properties, err := readPropertyColumns(store)
	if err != nil {
		return err
	}
	if parsed.IsEnabled(optionJSON) {
		return writeTickets(stdout, listed, properties, true)
	}
	ordered, prefixes := nest(listed)
	return writeTable(stdout, ordered, prefixes, properties)
}

// lsDocs lists the docs of docType as doc ls does. --tag and --parent, which only tickets have, are usage errors,
// and --all changes nothing, since doc ls hides no status.
func lsDocs(stdout io.Writer, store backend.DocStore, docType string, parsed cli.Arguments) error {
	if name, isGiven := firstGiven(parsed, optionTag, optionParent); isGiven {
		return cli.NewUsageError(fmt.Errorf("%s%s %w", longOptionStart, name, ErrTicketsOnlyOption))
	}
	return listDocs(stdout, store, docType, parsed)
}

// nest orders the tickets as a tree, each child after its parent in the order it was listed, and returns each
// ticket's tree prefix by id: the guides and branch that draw its place under its ancestors, empty for a root. A
// ticket whose parent isn't listed is a root, so a filter never hides a match.
func nest(tickets []ticket.Ticket) ([]ticket.Ticket, map[string]string) {
	listed := make(map[string]bool, len(tickets))
	for _, row := range tickets {
		listed[row.ID] = true
	}
	children := map[string][]ticket.Ticket{}
	var roots []ticket.Ticket
	for _, row := range tickets {
		if row.Parent != "" && row.Parent != row.ID && listed[row.Parent] {
			children[row.Parent] = append(children[row.Parent], row)
		} else {
			roots = append(roots, row)
		}
	}
	ordered := make([]ticket.Ticket, 0, len(tickets))
	prefixes := make(map[string]string, len(tickets))
	var visit func(row ticket.Ticket, guides, branch string)
	visit = func(row ticket.Ticket, guides, branch string) {
		if _, seen := prefixes[row.ID]; seen {
			return
		}
		prefixes[row.ID] = guides + branch
		ordered = append(ordered, row)
		kids := children[row.ID]
		for index, child := range kids {
			childGuides := guides
			switch branch {
			case treeBranch:
				childGuides += treeGuide
			case treeLastBranch:
				childGuides += treeGap
			}
			if index == len(kids)-1 {
				visit(child, childGuides, treeLastBranch)
			} else {
				visit(child, childGuides, treeBranch)
			}
		}
	}
	for _, row := range roots {
		visit(row, "", "")
	}
	// A parent cycle has no root; list its tickets flat rather than drop them.
	for _, row := range tickets {
		visit(row, "", "")
	}
	return ordered, prefixes
}

// firstGiven returns the first of the named options the arguments give, if any.
func firstGiven(parsed cli.Arguments, names ...string) (string, bool) {
	for _, name := range names {
		if _, exists := parsed.String(name); exists || parsed.IsEnabled(name) || len(parsed.Strings(name)) > 0 {
			return name, true
		}
	}
	return "", false
}
