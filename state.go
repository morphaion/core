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
	Positions map[ID]map[string]Position // per entity, per lifecycle name
}

// NewState returns an empty state.
func NewState() *State {
	return &State{
		Entities:  map[ID]Entity{},
		Relations: map[ID]Relation{},
		Attrs:     map[ID]map[string]any{},
		Positions: map[ID]map[string]Position{},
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
			p := s.Position(id, str("lifecycle"))
			s.setPosition(id, str("lifecycle"), arrive(p, str("from"), str("to"), names(e.Payload["entered"])))
		}
	case Started:
		for _, id := range e.Targets {
			p := s.Position(id, str("lifecycle"))
			p.InFlight = &Flight{From: str("from"), To: str("to"), Started: e.ID, Since: e.ValidAt}
			s.setPosition(id, str("lifecycle"), p)
		}
	case Aborted:
		for _, id := range e.Targets {
			p := s.Position(id, str("lifecycle"))
			p.InFlight = nil
			if to := str("else"); to != "" {
				p = arrive(p, str("from"), to, names(e.Payload["entered"]))
			}
			s.setPosition(id, str("lifecycle"), p)
		}
	}
}

// arrive moves a position to a leaf and remembers, for each state entered
// from outside, the leaf it was entered from (for Previous). The map is
// copied, so positions taken from earlier folds never change.
func arrive(p Position, from, to string, entered []string) Position {
	before := make(map[string]string, len(p.Before)+len(entered))
	for k, v := range p.Before {
		before[k] = v
	}
	if from != "" {
		for _, s := range entered {
			before[s] = from
		}
	}
	return Position{State: to, Before: before}
}

// names reads a list of names from a payload, as Go strings or as
// decoded JSON.
func names(v any) []string {
	switch l := v.(type) {
	case []string:
		return l
	case []any:
		out := make([]string, 0, len(l))
		for _, x := range l {
			if s, ok := x.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

// Position is where an entity stands in the named lifecycle ("" for the
// unnamed one). A zero Position means it is still in the initial state.
func (s *State) Position(entity ID, lifecycle string) Position {
	return s.Positions[entity][lifecycle]
}

func (s *State) setPosition(entity ID, lifecycle string, p Position) {
	if s.Positions[entity] == nil {
		s.Positions[entity] = map[string]Position{}
	}
	s.Positions[entity][lifecycle] = p
}
