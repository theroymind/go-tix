package backend

import "errors"

// Doc is a typed note that isn't a ticket, such as a decision, idea or spec. Type is the note type the Profile
// defines, Properties holds the note's other frontmatter, and Links the slugs its wikilinks name.
type Doc struct {
	ID         string         `json:"id"`
	Type       string         `json:"type"`
	Title      string         `json:"title"`
	Status     string         `json:"status,omitempty"`
	Properties map[string]any `json:"properties,omitempty"`
	Links      []string       `json:"links,omitempty"`
	Path       string         `json:"path"`
}

// DocStore is implemented by a backend whose store holds docs beside its tickets. Commands type-assert it; a backend
// without docs leaves it out and the doc commands report ErrNoDocs.
type DocStore interface {
	// ResolveDoc returns the doc id that an exact id or a unique prefix refers to.
	ResolveDoc(reference string) (string, error)
	// DocTypes returns the doc types the store holds, sorted.
	DocTypes() []string
	// DocStatuses returns the statuses a doc type lists, or none when its docs may hold any status.
	DocStatuses(docType string) []string
	// ListDocs returns the docs of one type, or of every type when docType is "".
	ListDocs(docType string) ([]Doc, error)
	ReadDoc(id string) (Doc, error)
	// ReadDocText returns the doc's source text, for tix doc show to print.
	ReadDocText(id string) ([]byte, error)
	// ApplyDoc makes every SetField change to the doc or none of them. Other changes fail with ErrUnsupported.
	ApplyDoc(id string, changes []Change) error
	// CreateDoc stores a new doc of type under an id the backend assigns from value.Title, ignoring value.ID, and
	// returns that id. An empty value.Status takes the type's first status, and value.Properties are set on it; a
	// status among them must be one of the type's, and the id, title and type property can't be among them. A
	// non-empty description replaces the template's text under the description heading, or under the title.
	CreateDoc(docType string, value Doc, description string) (string, error)
	// Backlinks returns the ids of every note that links to id, tickets, docs and unmapped notes alike, in id order.
	Backlinks(id string) ([]string, error)
}

// Template placeholders a new note's template may use: the title given, and today's date as YYYY-MM-DD.
const (
	PlaceholderTitle = "{{title}}"
	PlaceholderDate  = "{{date}}"
	// PlaceholderSlug and PlaceholderParent fill a ticket_directories entry with the new note's slug and its parent
	// note's directory.
	PlaceholderSlug   = "{slug}"
	PlaceholderParent = "{parent}"
	DateLayout        = "2006-01-02"
)

// Supersession is how a doc gives way to a newer one: its status becomes StatusSuperseded and SupersededByProperty
// names the newer doc. A doc type can be superseded only when its statuses include StatusSuperseded.
const (
	StatusSuperseded     = "superseded"
	SupersededByProperty = "superseded_by"
)

// ErrNoDocs reports a doc command run on a backend that doesn't implement DocStore.
var ErrNoDocs = errors.New("the backend has no docs")
