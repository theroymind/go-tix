// Package backend provides the Backend interface every tix ticket store implements, the changes it applies,
// the .tix directory and config every backend shares, and Open, which opens the configured backend.
package backend

import "github.com/theroymind/go-tix/contracts/ticket"

// Backend stores tickets. Each backend chooses its tickets' ids and the format they're kept in.
type Backend interface {
	// Resolve returns the id that an exact id or a unique prefix refers to.
	Resolve(reference string) (string, error)
	List() ([]ticket.Ticket, error)
	Read(id string) (ticket.Ticket, error)
	// Create stores a new ticket under an id the backend assigns, ignoring value.ID, and returns that id.
	Create(value ticket.Ticket) (string, error)
	// Apply makes every change to the ticket or none of them. It fails with ErrUnsupported for a change the
	// backend's format can't hold.
	Apply(id string, changes []Change) error
}

// TextReader is implemented by a backend whose tickets have a source text, such as a file, for tix show to print.
type TextReader interface {
	ReadText(id string) ([]byte, error)
}

// NotePather is implemented by a backend whose tickets and docs each live in one file, for tix path to print, so
// another app can find what sits beside a note without reading the backend's layout itself.
type NotePather interface {
	// NotePath returns the absolute path of the file that holds the ticket or doc.
	NotePath(id string) (string, error)
}

// CriterionTracker is implemented by a backend whose criteria carry a done state, so that tix done can refuse to
// complete a ticket while a criterion is unmet. A backend whose criteria always load unmet leaves it out.
type CriterionTracker interface {
	TracksCriteria()
}

// FileLister is implemented by a backend whose tickets can list the files they expect to touch, for tix add --file.
type FileLister interface {
	// ListsFiles reports whether the backend's tickets have a files section to write.
	ListsFiles() bool
}

// PropertyLister is implemented by a backend whose project names properties of its own, such as a task's scope, for
// tix ls and tix ready to show as columns.
type PropertyLister interface {
	// ListProperties returns the names of the properties to show, in column order.
	ListProperties() []string
	// PropertyValues returns each ticket's values for ListProperties by ticket id, in the same order, with "" for a
	// property the ticket doesn't hold.
	PropertyValues() (map[string][]string, error)
}

// TypeNamer is a Backend whose project calls the ticket types by names of its own, such as a vault whose epics are
// phases. Commands that take a --type accept those names beside the ticket types.
type TypeNamer interface {
	// TypeNames returns the project's names, sorted, each with the ticket type it stands for.
	TypeNames() []TypeName
}

// TypeName is a project's own name for a ticket type.
type TypeName struct {
	Name string
	Type ticket.Type
}

// StatusNamer is a Backend whose project calls the ticket statuses by names of its own, such as a vault whose open
// tasks are todo. Commands that take a --status accept those names beside the ticket statuses.
type StatusNamer interface {
	// StatusNames returns each ticket type's names, each with the ticket status it stands for.
	StatusNames() []StatusName
}

// StatusName is a project's own name for a ticket status in the tickets of one type.
type StatusName struct {
	Name   string
	Type   ticket.Type
	Status ticket.Status
}

// Change is one edit Apply makes to a ticket: SetField, RemoveField, CheckCriterion, UncheckCriterion, SetCriterion,
// AddCriterion, RemoveCriterion, SetFiles or SetBody.
type Change interface {
	isChange()
}

// SetField sets the ticket field named by its contract key to Value.
type SetField struct {
	Field string
	Value any
}

// RemoveField removes the field named by its contract key, or the property of that name. A required field, or one
// the ticket or doc doesn't hold, fails.
type RemoveField struct {
	Field string
}

// CheckCriterion marks the criterion at the 1-based Index met.
type CheckCriterion struct {
	Index int
}

// UncheckCriterion marks the criterion at the 1-based Index unmet.
type UncheckCriterion struct {
	Index int
}

// SetCriterion replaces the text of the criterion at the 1-based Index.
type SetCriterion struct {
	Index int
	Text  string
}

// AddCriterion appends an unmet criterion.
type AddCriterion struct {
	Text string
}

// RemoveCriterion deletes the criterion at the 1-based Index, so the ones after it move up a number.
type RemoveCriterion struct {
	Index int
}

// SetBody replaces everything in a ticket's or doc's note after its frontmatter with Text, on a backend whose
// notes have a body.
type SetBody struct {
	Text string
}

// SetFiles replaces the files the ticket lists with Paths, one per item, on a backend that is a FileLister.
type SetFiles struct {
	Paths []string
}

func (SetField) isChange()         {}
func (RemoveField) isChange()      {}
func (CheckCriterion) isChange()   {}
func (UncheckCriterion) isChange() {}
func (SetCriterion) isChange()     {}
func (AddCriterion) isChange()     {}
func (RemoveCriterion) isChange()  {}
func (SetFiles) isChange()         {}
func (SetBody) isChange()          {}
