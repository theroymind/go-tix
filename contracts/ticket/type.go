package ticket

import "slices"

type Type string

const (
	TypeEpic    Type = "epic"
	TypeFeature Type = "feature"
	// TypeStory is the v1 YAML spelling of a feature.
	TypeStory Type = "story"
	TypeTask  Type = "task"
)

var Types = []Type{TypeEpic, TypeFeature, TypeTask}

func (ticketType Type) IsValid() bool {
	return ticketType == TypeStory || slices.Contains(Types, ticketType)
}
