package tix

import (
	"testing"

	"github.com/theroymind/railyard-cli"
)

// specifications lists every command's options, so a new command's options join the short-name check.
var specifications = map[string]cli.Specification{
	"add": addSpecification, "body": bodySpecification, "show": showSpecification, "ls": lsSpecification,
	"doc": docSpecification, "gate": gateSpecification, "context": contextSpecification,
	"backlinks": backlinksSpecification, "lint": lintSpecification, "tick": markSpecification,
	"ac": criterionSpecification, "init": initSpecification, "done": doneSpecification, "ready": readySpecification,
}

func TestShortNamesMeanOneOptionEverywhere(t *testing.T) {
	shared := map[string]cli.Option{}
	for _, option := range []cli.Option{typeOption, statusOption, parentOption, jsonOption, allOption, descriptionOption} {
		shared[option.Name] = option
	}
	nameByShort := map[string]string{}
	for command, specification := range specifications {
		for _, option := range specification.Options {
			if want, isShared := shared[option.Name]; isShared && option.Short != want.Short {
				t.Errorf("%s: --%s has short name %q, expected %q", command, option.Name, option.Short, want.Short)
			}
			if option.Short == "" {
				continue
			}
			if name, seen := nameByShort[option.Short]; seen && name != option.Name {
				t.Errorf("%s: -%s is --%s here and --%s elsewhere", command, option.Short, option.Name, name)
			}
			nameByShort[option.Short] = option.Name
		}
	}
}
