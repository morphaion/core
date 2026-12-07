package state

import (
	"maps"
	"reflect"
	"slices"
	"time"

	"github.com/morphaion/core/model"
)

// State is a derived snapshot. It is never stored:
//
//	State(at) = fold(apply, State0, sort(Events seen at at))
type State struct {
	Entities  map[model.ID]model.Entity
	Relations map[model.ID]model.Relation
	Attrs     map[model.ID]map[string]any
	Positions map[model.ID]map[string]model.Position // per entity, per lifecycle name
	Types     map[model.ID]model.TypeDef             // the current version of each type
	Conflicts []Conflict                             // same-valid-time conflicts (semantics 1.2)
}

// Conflict is two events, neither a cause of the other, that give the
// same slot of an entity different values at the same valid time. The
// fold still applies both in the total order, but the result is reported,
// never trusted silently (semantics 1.2). It stays until an actor records
// a resolving event.
type Conflict struct {
	Entity  model.ID
	Slot    string // "attr:<name>" or "lifecycle:<name>"
	ValidAt time.Time
	Events  [2]model.ID // in event order
}

// NewState returns an empty state.
func NewState() *State {
	return &State{
		Entities:  map[model.ID]model.Entity{},
		Relations: map[model.ID]model.Relation{},
		Attrs:     map[model.ID]map[string]any{},
		Positions: map[model.ID]map[string]model.Position{},
		Types:     map[model.ID]model.TypeDef{},
	}
}

// Fold derives the state at a point: the events it sees, in the total
// order of semantics 1.1.
func Fold(events []model.Event, at At) *State {
	sel := make([]model.Event, 0, len(events))
	for _, e := range events {
		if at.Sees(e) {
			sel = append(sel, e)
		}
	}
	Sort(sel)
	s := NewState()
	for _, e := range sel {
		s.apply(e)
	}
	s.Conflicts = conflicts(sel)
	return s
}

// apply folds one event into the state. Unknown event types change
// nothing here; their meaning comes from type definitions and rules.
func (s *State) apply(e model.Event) {
	switch e.Type {
	case model.EntityCreated:
		for _, id := range e.Targets {
			s.Entities[id] = model.Entity{ID: id, Type: model.ID(e.Text("type"))}
		}
	case model.AttributeSet:
		for _, id := range e.Targets {
			if s.Attrs[id] == nil {
				s.Attrs[id] = map[string]any{}
			}
			s.Attrs[id][e.Text("name")] = e.Payload["value"]
		}
	case model.RelationCreated:
		for _, id := range e.Targets {
			s.Relations[id] = model.Relation{
				ID: id, Type: model.ID(e.Text("type")),
				Source: model.ID(e.Text("source")), Target: model.ID(e.Text("target")),
			}
		}
	case model.RelationEnded:
		for _, id := range e.Targets {
			delete(s.Relations, id)
		}
	case model.TypeDefined, model.TypeRevised:
		if def, ok := e.Payload["def"].(model.TypeDef); ok {
			s.Types[def.ID] = def
		}
	case model.Transitioned, model.Started, model.Aborted:
		s.applyLifecycle(e)
	}
}

// applyLifecycle moves the targets of a lifecycle event.
func (s *State) applyLifecycle(e model.Event) {
	s.move(e, func(p model.Position) model.Position {
		switch e.Type {
		case model.Started:
			p.InFlight = &model.Flight{From: e.Text("from"), To: e.Text("to"), Started: e.ID, Since: e.ValidAt}
		case model.Aborted:
			p.InFlight = nil
			if to := e.Text("else"); to != "" {
				p = arrive(p, e.Text("from"), to, names(e.Payload["entered"]))
			}
		default:
			p = arrive(p, e.Text("from"), e.Text("to"), names(e.Payload["entered"]))
		}
		return p
	})
}

// move changes the position of every target in the event's lifecycle.
func (s *State) move(e model.Event, f func(model.Position) model.Position) {
	lc := e.Text("lifecycle")
	for _, id := range e.Targets {
		if s.Positions[id] == nil {
			s.Positions[id] = map[string]model.Position{}
		}
		s.Positions[id][lc] = f(s.Positions[id][lc])
	}
}

// Position is where an entity stands in the named lifecycle ("" for the
// unnamed one). A zero Position means it is still in the initial state.
func (s *State) Position(entity model.ID, lifecycle string) model.Position {
	return s.Positions[entity][lifecycle]
}

// arrive moves a position to a leaf and remembers, for each state entered
// from outside, the leaf it was entered from (for Previous). The map is
// copied, so positions taken from earlier folds never change.
func arrive(p model.Position, from, to string, entered []string) model.Position {
	before := make(map[string]string, len(p.Before)+len(entered))
	maps.Copy(before, p.Before)
	if from != "" {
		for _, s := range entered {
			before[s] = from
		}
	}
	return model.Position{State: to, Before: before}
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

// write is one value an event gives one slot of one entity.
type write struct {
	event model.ID
	value any
}

// slotKey groups writes that compete: same entity, same slot, same
// valid time.
type slotKey struct {
	entity model.ID
	slot   string
	valid  int64
}

// conflicts finds the same-valid-time conflicts among sorted events
// (semantics 1.2): different values for one slot, neither event a cause
// of the other. Attributes and lifecycle positions are slots.
func conflicts(sorted []model.Event) []Conflict {
	byID := make(map[model.ID]model.Event, len(sorted))
	for _, e := range sorted {
		byID[e.ID] = e
	}
	keys, writes := slotWrites(sorted)
	var out []Conflict
	for _, k := range keys {
		ws := writes[k]
		for i, a := range ws {
			for _, b := range ws[i+1:] {
				if competes(byID, a, b) {
					out = append(out, Conflict{
						Entity: k.entity, Slot: k.slot,
						ValidAt: byID[a.event].ValidAt, Events: [2]model.ID{a.event, b.event},
					})
				}
			}
		}
	}
	return slices.Clip(out)
}

// slotWrites groups the writes of sorted events by entity, slot and valid
// time, and returns the keys in the order they first appear.
func slotWrites(sorted []model.Event) ([]slotKey, map[slotKey][]write) {
	writes := map[slotKey][]write{}
	var keys []slotKey
	for _, e := range sorted {
		slot, value, ok := slotOf(e)
		if !ok {
			continue
		}
		for _, id := range e.Targets {
			k := slotKey{id, slot, e.ValidAt.UnixNano()}
			if writes[k] == nil {
				keys = append(keys, k)
			}
			writes[k] = append(writes[k], write{e.ID, value})
		}
	}
	return keys, writes
}

// slotOf names the slot an event writes and the value it writes there.
func slotOf(e model.Event) (slot string, value any, ok bool) {
	switch e.Type {
	case model.AttributeSet:
		return "attr:" + e.Text("name"), e.Payload["value"], true
	case model.Transitioned:
		return "lifecycle:" + e.Text("lifecycle"), e.Text("to"), true
	}
	return "", nil, false
}

// competes reports whether two writes to one slot disagree and neither
// event is a cause of the other.
func competes(byID map[model.ID]model.Event, a, b write) bool {
	return !reflect.DeepEqual(a.value, b.value) &&
		!model.CausedBy(byID, b.event, a.event) && !model.CausedBy(byID, a.event, b.event)
}
