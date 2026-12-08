package backend

import (
	"io/fs"
	"slices"

	"github.com/theroymind/go-tix/contracts/ticket"
)

const (
	configFieldPrefix     = "prefix"
	configFieldBackend    = "backend"
	configFieldVault      = "vault"
	problemPrefixMismatch = "prefix must match "
	problemVaultRequired  = "Invalid input: the vault backend needs a profile"
	temporaryFileSuffix   = ".tmp"
	yamlIndent            = 2
	fieldSeparator        = "."
	clashMapsTo           = " map to "
	clashSeparator        = "; "
	gitDirectoryName      = ".git" // the git folder at the top of a non-bare repo's first worktree
	gitExecutable         = "git"
)

const (
	profileFieldTickets           = "tickets"
	profileFieldDocs              = "docs"
	profileFieldTicketTemplates   = "ticket_templates"
	profileFieldTicketDirectories = "ticket_directories"
	profileFieldContextStopTypes  = "context_stop_types"
	profileFieldRequiredSections  = "required_sections"
	profileFieldWording           = "wording"
	wordingFieldMinCriteria       = "min_criteria"
	wordingFieldMaxCriteria       = "max_criteria"
	wordingFieldMaxCriterionWords = "max_criterion_words"
	wordingFieldBannedWords       = "banned_words"
	mappingFieldTicketType        = "ticket_type"
	docFieldDirectory             = "directory"
	profileFieldUncategorized     = "uncategorized_directory"
	placeholderSample             = "x"
	placeholderBraces             = "{}"
	mappingFieldStatuses          = "statuses"
	mappingFieldFields            = "fields"

	problemNoTicketTypes     = "Invalid input: expected at least one ticket note type"
	problemNoStatuses        = "Invalid input: expected at least one status"
	problemTicketAndDoc      = "Invalid input: a note type can't be both a ticket and a doc"
	problemTemplateNotTicket = "Invalid input: expected a note type listed in tickets"
	problemDirectoryNotLocal = "Invalid input: expected a directory inside the vault root, such as tasks"
	problemStopTypeUnknown   = "Invalid input: expected a note type listed in tickets or docs"
	problemEmptyHeading      = "Invalid input: expected a heading's text"
	problemNegativeLimit     = "Invalid input: expected 0, for no limit, or more"
	problemMaxBelowMin       = "Invalid input: expected max_criteria to be at least min_criteria"
	problemEmptyWord         = "Invalid input: expected a word or phrase"
	problemStatusNamedOther  = "Invalid input: expected a note status named after a ticket status to map to it, but "
	problemSharedStatus      = "Invalid input: expected each note status to map to its own ticket status, but "
)

// Profile defaults, which suit an Obsidian vault kept in docs/ whose notes carry a type property.
const (
	DefaultVaultRoot          = "docs"
	DefaultTypeProperty       = "type"
	DefaultCriteriaHeading    = "Acceptance criteria"
	DefaultDescriptionHeading = "Description"
	DefaultSummaryProperty    = "summary"
	DefaultCommitsProperty    = "commits"
)

const (
	DirectoryPermission fs.FileMode = 0o777
	FilePermission      fs.FileMode = 0o666
)

const (
	KindYAML  Kind = "yaml"
	KindVault Kind = "vault"
)

// Kinds are the backends a config may name.
var Kinds = []Kind{KindYAML, KindVault}

// LinkFields are the ticket fields a Profile can fill from a note property holding wikilinks or slugs.
var LinkFields = []string{ticket.FieldDependencies, ticket.FieldParent}

var TextFields = []string{ticket.FieldExternalID, ticket.FieldExternalURL}

var MappedFields = slices.Concat(LinkFields, TextFields)

var (
	commonDirectoryArguments = []string{"rev-parse", "--git-common-dir"}
	prefixArguments          = []string{"rev-parse", "--show-prefix"}
)
