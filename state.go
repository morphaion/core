package core

import (
	"sort"
	"time"
)

// State is a derived snapshot. It is never stored:
//
//	State(t) = fold(apply, State0, Events <= t)
type State struct {
	Entities  map[ID]Entity
	Relations map[ID]Relation
	Attrs     map[ID]map[string]any
	Status    map[ID]string // current lifecycle state per entity
}

// NewState returns an empty state.
func NewState() *State {
	return &State{
		Entities:  map[ID]Entity{},
		Relations: map[ID]Relation{},
		Attrs:     map[ID]map[string]any{},
		Status:    map[ID]string{},
	}
}

// Fold derives the state as it was valid at validAt, as known at asOf.
// A zero time means "no limit".
func Fold(events []Event, validAt, asOf time.Time) *State {
	sel := make([]Event, 0, len(events))
	for _, e := range events {
		if !validAt.IsZero() && e.ValidAt.After(validAt) {
			continue
		}
		if !asOf.IsZero() && e.RecordedAt.After(asOf) {
			continue
		}
		sel = append(sel, e)
	}
	sort.SliceStable(sel, func(i, j int) bool {
		if !sel[i].ValidAt.Equal(sel[j].ValidAt) {
			return sel[i].ValidAt.Before(sel[j].ValidAt)
		}
		return sel[i].RecordedAt.Before(sel[j].RecordedAt)
	})
	s := NewState()
	for _, e := range sel {
		s.Apply(e)
	}
	return s
}

// Apply folds one event into the state. Unknown event types change
// nothing here; their meaning comes from type definitions and rules.
func (s *State) Apply(e Event) {
	str := func(k string) string { v, _ := e.Payload[k].(string); return v }
	switch e.Type {
	case EntityCreated:
		for _, id := range e.Targets {
			s.Entities[id] = Entity{ID: id, Type: ID(str("type"))}
		}
	case AttributeSet:
		for _, id := range e.Targets {
			if s.Attrs[id] == nil {
				s.Attrs[id] = map[string]any{}
			}
			s.Attrs[id][str("name")] = e.Payload["value"]
		}
	case RelationCreated:
		for _, id := range e.Targets {
			s.Relations[id] = Relation{
				ID: id, Type: ID(str("type")),
				Source: ID(str("source")), Target: ID(str("target")),
			}
		}
	case RelationEnded:
		for _, id := range e.Targets {
			delete(s.Relations, id)
		}
	case Transitioned:
		for _, id := range e.Targets {
			s.Status[id] = str("to")
		}
	}
}
