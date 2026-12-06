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
	shortByName := map[string]string{}
	nameByShort := map[string]string{}
	for command, specification := range specifications {
		for _, option := range specification.Options {
			if option.Short == "" {
				continue
			}
			if short, seen := shortByName[option.Name]; seen && short != option.Short {
				t.Errorf("%s: --%s is -%s here and -%s elsewhere", command, option.Name, option.Short, short)
			}
			if name, seen := nameByShort[option.Short]; seen && name != option.Name {
				t.Errorf("%s: -%s is --%s here and --%s elsewhere", command, option.Short, option.Name, name)
			}
			shortByName[option.Name] = option.Short
			nameByShort[option.Short] = option.Name
		}
	}
	for name := range map[string]bool{optionType: true, optionStatus: true, optionParent: true, optionJSON: true, optionAll: true, optionDescription: true} {
		if shortByName[name] == "" {
			t.Errorf("--%s has no short name", name)
		}
	}
}
