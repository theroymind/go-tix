// Package starter provides the vault tix init sets up by default: its profile and the note templates that profile
// names.
package starter

import (
	"embed"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/theroymind/go-tix/contracts/ticket"
	"github.com/theroymind/go-tix/internal/tix/backend"
)

//go:embed templates/*.md
var templates embed.FS

const (
	templateDirectory      = "templates"
	epicNoteType           = "epic"
	featureNoteType        = "feature"
	taskNoteType           = "task"
	ideaNoteType           = "idea"
	featureDirectory       = "features/" + backend.PlaceholderSlug
	taskDirectory          = backend.PlaceholderParent + "/tasks"
	uncategorizedDirectory = "features/uncategorized"
	ideaDirectory          = "ideas"
	filesHeading           = "Files"
	noteStatusDraft        = "draft"
	noteStatusTodo         = "todo"
	noteStatusInProgress   = "in-progress"
	noteStatusInReview     = "in-review"
	noteStatusDone         = "done"
	noteStatusOpen         = "open"
	propertyDependsOn      = "depends_on"
	propertyFeature        = "feature"
	propertyScope          = "scope"
	propertyReview         = "review"
	templateExtension      = ".md"
	taskMinCriteria        = 3
	taskMaxCriteria        = 7
	taskMaxCriterionWords  = 20
)

// taskBannedWords are words that leave a task's reader to guess what is meant, so tix lint flags them.
var taskBannedWords = []string{
	"should", "properly", "correctly", "appropriate", "appropriately", "robust", "various", "etc", "as needed",
	"if possible",
}

// ErrTemplateExists reports a template file already in the vault, which tix init won't overwrite.
var ErrTemplateExists = errors.New("already exists")

// Profile returns the default vault profile rooted at root: epics, features and tasks as tickets, ideas as docs, each
// started from its template. Each feature gets a directory under features/ with its tasks in a tasks/ directory
// inside it, a task with no feature goes under features/uncategorized/, and ideas go in ideas/. Tasks carry wording
// rules: three to seven criteria of at most twenty words each, and no vague words.
func Profile(root string) backend.Profile {
	statuses := map[string]ticket.Status{
		noteStatusDraft:      ticket.StatusDraft,
		noteStatusTodo:       ticket.StatusOpen,
		noteStatusInProgress: ticket.StatusInProgress,
		noteStatusInReview:   ticket.StatusInReview,
		noteStatusDone:       ticket.StatusCompleted,
	}
	epic := backend.TicketMapping{TicketType: ticket.TypeEpic, Statuses: statuses}
	feature := backend.TicketMapping{TicketType: ticket.TypeFeature, Statuses: statuses, Fields: map[string]string{epicNoteType: ticket.FieldParent}}
	task := backend.TicketMapping{
		TicketType: ticket.TypeTask,
		Statuses:   statuses,
		Fields:     map[string]string{propertyDependsOn: ticket.FieldDependencies, propertyFeature: ticket.FieldParent},
	}
	idea := backend.DocMapping{
		Statuses:  []string{noteStatusOpen},
		Template:  templatePath(ideaNoteType),
		Directory: ideaDirectory,
	}
	return backend.Profile{
		Root:            root,
		TypeProperty:    backend.DefaultTypeProperty,
		Tickets:         map[string]backend.TicketMapping{epicNoteType: epic, featureNoteType: feature, taskNoteType: task},
		Docs:            map[string]backend.DocMapping{ideaNoteType: idea},
		CriteriaHeading: backend.DefaultCriteriaHeading,
		TicketTemplates: map[string]string{
			epicNoteType:    templatePath(epicNoteType),
			featureNoteType: templatePath(featureNoteType),
			taskNoteType:    templatePath(taskNoteType),
		},
		TicketDirectories: map[string]string{
			epicNoteType:    "epics/" + backend.PlaceholderSlug,
			featureNoteType: featureDirectory,
			taskNoteType:    taskDirectory,
		},
		UncategorizedDirectory: uncategorizedDirectory,
		FilesHeading:           filesHeading,
		ListProperties:         []string{propertyScope, propertyReview},
		RequiredSections: map[string][]string{
			epicNoteType:    {backend.DefaultDescriptionHeading, backend.DefaultCriteriaHeading},
			featureNoteType: {backend.DefaultDescriptionHeading, backend.DefaultCriteriaHeading},
			taskNoteType:    {backend.DefaultDescriptionHeading, filesHeading, backend.DefaultCriteriaHeading},
		},
		Wording: map[string]backend.WordingRules{
			taskNoteType: {
				MinCriteria:       taskMinCriteria,
				MaxCriteria:       taskMaxCriteria,
				MaxCriterionWords: taskMaxCriterionWords,
				BannedWords:       slices.Clone(taskBannedWords),
			},
		},
	}
}

// WriteTemplates writes every template the default profile names under vaultDirectory, refusing before writing
// anything when one is already there.
func WriteTemplates(vaultDirectory string) error {
	entries, err := templates.ReadDir(templateDirectory)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		path := filepath.Join(vaultDirectory, templateDirectory, entry.Name())
		if _, err := os.Stat(path); err == nil {
			return &fs.PathError{Op: "write template", Path: path, Err: ErrTemplateExists}
		} else if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Join(vaultDirectory, templateDirectory), backend.DirectoryPermission); err != nil {
		return err
	}
	for _, entry := range entries {
		contents, err := templates.ReadFile(templateDirectory + "/" + entry.Name())
		if err != nil {
			return err
		}
		path := filepath.Join(vaultDirectory, templateDirectory, entry.Name())
		if err := os.WriteFile(path, contents, backend.FilePermission); err != nil {
			return err
		}
	}
	return nil
}

func templatePath(noteType string) string {
	return templateDirectory + "/" + noteType + templateExtension
}
