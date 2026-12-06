// Package vaultstore provides the vault backend, which reads tickets from the notes of an Obsidian vault, mapping
// them through the Profile in .tix/config.yml.
package vaultstore

import (
	"errors"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/theroymind/go-tix/contracts/ticket"
	"github.com/theroymind/go-tix/internal/tix/backend"
	"github.com/theroymind/go-tix/internal/tix/vault"
)

// Store reads the ticket and doc notes under Root. Its Profile has its defaults filled in, and Base is the directory
// holding .tix, which a doc's path is given relative to.
type Store struct {
	Root    string
	Base    string
	Profile backend.Profile
}

// ticketNote is a note the Profile maps onto a ticket.
type ticketNote struct {
	note    *vault.Note
	mapping backend.TicketMapping
}

var (
	_ backend.Backend          = Store{}
	_ backend.TextReader       = Store{}
	_ backend.CriterionTracker = Store{}
	_ backend.NotePather       = Store{}
	_ backend.TypeNamer        = Store{}
	_ backend.StatusNamer      = Store{}
	_ backend.PropertyLister   = Store{}
)

// ListProperties returns the properties the Profile names for tix ls and tix ready to show.
func (store Store) ListProperties() []string {
	return store.Profile.ListProperties
}

// PropertyValues returns each ticket note's scalar values for ListProperties, by slug.
func (store Store) PropertyValues() (map[string][]string, error) {
	notes, err := store.ticketNotes()
	if err != nil {
		return nil, err
	}
	values := make(map[string][]string, len(notes))
	for slug, found := range notes {
		row := make([]string, len(store.Profile.ListProperties))
		for index, property := range store.Profile.ListProperties {
			if node := found.note.Property(property); node != nil && node.Kind == yaml.ScalarNode {
				row[index] = node.Value
			}
		}
		values[slug] = row
	}
	return values, nil
}

// TypeNames returns the vault's note types that are tickets, sorted, each with the ticket type it stands for.
func (store Store) TypeNames() []backend.TypeName {
	var names []backend.TypeName
	for _, noteType := range slices.Sorted(maps.Keys(store.Profile.Tickets)) {
		names = append(names, backend.TypeName{Name: noteType, Type: store.Profile.Tickets[noteType].TicketType})
	}
	return names
}

// StatusNames returns the note statuses each ticket note type maps, in type then status order, each with the ticket
// type and status it stands for.
func (store Store) StatusNames() []backend.StatusName {
	var names []backend.StatusName
	for _, noteType := range slices.Sorted(maps.Keys(store.Profile.Tickets)) {
		mapping := store.Profile.Tickets[noteType]
		for _, noteStatus := range slices.Sorted(maps.Keys(mapping.Statuses)) {
			names = append(names, backend.StatusName{Name: noteStatus, Type: mapping.TicketType, Status: mapping.Statuses[noteStatus]})
		}
	}
	return names
}

// TracksCriteria marks a vault's criteria as carrying a done state: each is a checkbox, ticked or not.
func (Store) TracksCriteria() {}

// Open is the vault backend's backend.Opener. The vault's root is relative to the directory holding .tix.
func Open(tixDirectory string, config backend.Config) (backend.Backend, error) {
	var profile backend.Profile
	if config.Vault != nil {
		profile = *config.Vault
	}
	profile = profile.WithDefaults()
	base := filepath.Dir(tixDirectory)
	return Store{Root: filepath.Join(base, profile.Root), Base: base, Profile: profile}, nil
}

// walkNotes parses every note under Root and calls visit on each. Hidden directories and the templates the Profile
// names are skipped.
func (store Store) walkNotes(visit func(note *vault.Note) error) error {
	templates := map[string]bool{}
	for _, template := range store.Profile.Templates() {
		templates[filepath.Join(store.Root, template)] = true
	}
	return filepath.WalkDir(store.Root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if path != store.Root && strings.HasPrefix(entry.Name(), hiddenPrefix) {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != noteExtension || templates[path] {
			return nil
		}
		note, err := vault.Read(path)
		if err != nil {
			return err
		}
		return visit(note)
	})
}

// ticketNotes returns the notes whose type is a ticket type, by slug.
func (store Store) ticketNotes() (map[string]ticketNote, error) {
	notes := map[string]ticketNote{}
	err := store.walkNotes(func(note *vault.Note) error {
		mapping, isTicket := ticketMapping(store.Profile, note)
		if !isTicket {
			return nil
		}
		if other, exists := notes[note.Slug]; exists {
			return duplicateSlug(note.Path, other.note.Path)
		}
		notes[note.Slug] = ticketNote{note: note, mapping: mapping}
		return nil
	})
	return notes, err
}

func (store Store) ticketNote(id string) (ticketNote, error) {
	notes, err := store.ticketNotes()
	if err != nil {
		return ticketNote{}, err
	}
	found, exists := notes[id]
	if !exists {
		return ticketNote{}, backend.NoMatch(id)
	}
	return found, nil
}

// NotePath returns the absolute path of the ticket's or doc's note.
func (store Store) NotePath(id string) (string, error) {
	found, err := store.ticketNote(id)
	if errors.Is(err, backend.ErrNoMatch) {
		doc, docErr := store.docNote(id)
		if docErr != nil {
			return "", docErr
		}
		return filepath.Abs(doc.note.Path)
	}
	if err != nil {
		return "", err
	}
	return filepath.Abs(found.note.Path)
}

// Resolve returns the slug of the ticket note that reference names exactly or is the unique prefix of.
func (store Store) Resolve(reference string) (string, error) {
	notes, err := store.ticketNotes()
	if err != nil {
		return "", err
	}
	return resolveReference(reference, slices.Sorted(maps.Keys(notes)))
}

func resolveReference(reference string, slugs []string) (string, error) {
	if reference == "" {
		return "", backend.NoMatch(reference)
	}
	if slices.Contains(slugs, reference) {
		return reference, nil
	}
	var matches []string
	for _, slug := range slugs {
		if strings.HasPrefix(slug, reference) {
			matches = append(matches, slug)
		}
	}
	switch len(matches) {
	case 0:
		return "", backend.NoMatch(reference)
	case 1:
		return matches[0], nil
	default:
		return "", backend.Ambiguous(reference, matches)
	}
}

// List returns every ticket note's ticket, in slug order.
func (store Store) List() ([]ticket.Ticket, error) {
	notes, err := store.ticketNotes()
	if err != nil {
		return nil, err
	}
	tickets := make([]ticket.Ticket, 0, len(notes))
	for _, slug := range slices.Sorted(maps.Keys(notes)) {
		mapped, err := toTicket(store.Profile, notes[slug].mapping, notes[slug].note)
		if err != nil {
			return nil, err
		}
		tickets = append(tickets, mapped)
	}
	return tickets, nil
}

func (store Store) Read(id string) (ticket.Ticket, error) {
	found, err := store.ticketNote(id)
	if err != nil {
		return ticket.Ticket{}, err
	}
	return toTicket(store.Profile, found.mapping, found.note)
}

// ReadText returns the note's Markdown, once it has mapped onto a valid ticket, with each criterion's checkbox
// carrying its 1-based number as its list marker, the number tick, untick and ac set take. The note on disk is
// unchanged.
func (store Store) ReadText(id string) ([]byte, error) {
	found, err := store.ticketNote(id)
	if err != nil {
		return nil, err
	}
	if _, err := toTicket(store.Profile, found.mapping, found.note); err != nil {
		return nil, err
	}
	_, boxes, err := criterionBoxes(store.Profile, found.note)
	if errors.Is(err, vault.ErrSectionNotFound) {
		// A note without the section, such as an epic, has no criteria to number.
		return found.note.Render(), nil
	}
	if err != nil {
		return nil, err
	}
	return found.note.Numbered(boxes).Render(), nil
}
