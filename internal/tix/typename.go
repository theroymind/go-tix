package tix

import (
	"fmt"
	"strings"

	"github.com/theroymind/go-tix/contracts/ticket"
	"github.com/theroymind/go-tix/internal/tix/backend"
	"github.com/theroymind/railyard-cli"
)

// parseType returns the ticket type --type names, or "" when the option is absent. The value is a ticket type, or
// one of the project's own names for one when the backend has them, such as "phase" for an epic in a vault. The
// error for any other value also lists docTypes, the doc types the command takes beside the ticket types.
func parseType(parsed cli.Arguments, store backend.Backend, docTypes []string) (ticket.Type, error) {
	value, exists := parsed.String(optionType)
	if !exists {
		return "", nil
	}
	return resolveType(value, store, docTypes)
}

// resolveType returns the ticket type value names, as parseType does, and a usage error for any other value.
func resolveType(value string, store backend.Backend, docTypes []string) (ticket.Type, error) {
	// Older vaults map their feature notes to epics. Respect explicit mappings first.
	names := typeNames(store)
	for _, name := range names {
		if name.Name == value {
			return name.Type, nil
		}
	}
	if value == string(ticket.TypeStory) {
		value = string(ticket.TypeFeature)
	}
	if ticket.Type(value).IsValid() {
		return ticket.Type(value), nil
	}
	return "", cli.NewUsageError(fmt.Errorf("%s%s %q %w: expected %s", longOptionStart, optionType, value, ErrInvalidOption, typeChoices(names, docTypes)))
}

// typeChoices lists the types a --type takes, in the project's own names when it has them: `feature, task`, or
// `epic, feature, task` with none. With doc types it names both kinds: `a ticket type (feature, task) or a doc type
// (idea, spec)`.
func typeChoices(names []backend.TypeName, docTypes []string) string {
	var ticketTypes []string
	for _, name := range names {
		ticketTypes = append(ticketTypes, name.Name)
	}
	if len(names) == 0 {
		for _, ticketType := range ticket.Types {
			ticketTypes = append(ticketTypes, string(ticketType))
		}
	}
	choices := strings.Join(ticketTypes, choicesSeparator)
	if len(docTypes) == 0 {
		return choices
	}
	return fmt.Sprintf(typeChoicesWithDocs, choices, strings.Join(docTypes, choicesSeparator))
}

// typeNames returns the project's own names for the ticket types, or none when the backend has no such names.
func typeNames(store backend.Backend) []backend.TypeName {
	namer, hasNames := store.(backend.TypeNamer)
	if !hasNames {
		return nil
	}
	return namer.TypeNames()
}

// docTypes returns the doc types the backend holds, or none when it holds no docs.
func docTypes(store backend.Backend) []string {
	docStore, hasDocs := store.(backend.DocStore)
	if !hasDocs {
		return nil
	}
	return docStore.DocTypes()
}
