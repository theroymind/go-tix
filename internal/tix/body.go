package tix

import (
	"io"
	"os"
	"strings"
	"time"

	"github.com/theroymind/go-tix/contracts/ticket"
	"github.com/theroymind/go-tix/contracts/timestamp"
	"github.com/theroymind/go-tix/internal/tix/backend"
	"github.com/theroymind/railyard-cli"
)

var bodySpecification = cli.Specification{
	Options:           []cli.Option{{Name: optionFile, Type: cli.OptionTypeString}},
	AllowsPositionals: true,
}

// runBody replaces everything after a ticket's or doc's frontmatter with the text read from --file, or from stdin
// without it. Empty text is refused, since it most likely means the input went astray.
func runBody(arguments []string, stdin io.Reader, _ io.Writer) error {
	parsed, err := cli.Parse(arguments, bodySpecification)
	if err != nil {
		return err
	}
	if len(parsed.Positionals) != 1 {
		return cli.NewUsageError(ErrExpectedOneReference)
	}
	text, err := readBody(parsed, stdin)
	if err != nil {
		return err
	}
	if strings.TrimSpace(text) == "" {
		return ErrEmptyBody
	}
	store, err := openBackend()
	if err != nil {
		return err
	}
	id, apply, err := resolveAny(store, parsed.Positionals[0])
	if err != nil {
		return err
	}
	return apply(id, []backend.Change{
		backend.SetBody{Text: text},
		backend.SetField{Field: ticket.FieldUpdatedAt, Value: timestamp.Format(time.Now())},
	})
}

func readBody(parsed cli.Arguments, stdin io.Reader) (string, error) {
	path, hasFile := parsed.String(optionFile)
	if !hasFile {
		text, err := io.ReadAll(stdin)
		return string(text), err
	}
	text, err := os.ReadFile(path)
	return string(text), err
}
