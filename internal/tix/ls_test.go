package tix

import (
	"slices"
	"testing"

	"github.com/theroymind/go-tix/contracts/ticket"
)

func TestNest(t *testing.T) {
	tests := []struct {
		name     string
		tickets  []ticket.Ticket
		ids      []string
		prefixes []string
	}{
		{
			"Each child follows its parent, a level deeper",
			[]ticket.Ticket{{ID: "epic"}, {ID: "other"}, {ID: "task", Parent: "epic"}, {ID: "sub", Parent: "task"}},
			[]string{"epic", "task", "sub", "other"},
			[]string{"", "└─ ", "   └─ ", ""},
		},
		{
			"A ticket whose parent isn't listed is a root",
			[]ticket.Ticket{{ID: "task", Parent: "hidden"}, {ID: "sub", Parent: "task"}},
			[]string{"task", "sub"},
			[]string{"", "└─ "},
		},
		{
			"Siblings branch, and a guide runs past a parent with a later sibling",
			[]ticket.Ticket{{ID: "epic"}, {ID: "one", Parent: "epic"}, {ID: "two", Parent: "epic"}, {ID: "task", Parent: "one"}},
			[]string{"epic", "one", "task", "two"},
			[]string{"", "├─ ", "│  └─ ", "└─ "},
		},
		{
			"A parent cycle is listed flat rather than dropped",
			[]ticket.Ticket{{ID: "a", Parent: "b"}, {ID: "b", Parent: "a"}, {ID: "self", Parent: "self"}},
			[]string{"self", "a", "b"},
			[]string{"", "", "└─ "},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ordered, prefixes := nest(tt.tickets)
			var ids, gotPrefixes []string
			for _, row := range ordered {
				ids = append(ids, row.ID)
				gotPrefixes = append(gotPrefixes, prefixes[row.ID])
			}
			if !slices.Equal(ids, tt.ids) || !slices.Equal(gotPrefixes, tt.prefixes) {
				t.Errorf("nest() = %v with prefixes %q, want %v with %q", ids, gotPrefixes, tt.ids, tt.prefixes)
			}
		})
	}
}
