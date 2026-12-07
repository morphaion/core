package state

import (
	"slices"
	"testing"
	"time"

	"github.com/morphaion/core/model"
)

func day(d int) time.Time { return time.Date(2026, 12, d, 9, 0, 0, 0, time.UTC) }

// at is the point valid on day v, as known on day k.
func at(v, k int) At { return At{Valid: day(v), Known: day(k)} }

func ev(id string, typ model.ID, valid, recorded time.Time, target model.ID, payload map[string]any) model.Event {
	return model.Event{
		ID: model.ID(id), Type: typ, Actor: model.System,
		Targets: []model.ID{target}, Payload: payload,
		ValidAt: valid, RecordedAt: recorded, Epoch: model.FirstEpoch,
	}
}

func set(id string, valid, recorded time.Time, target model.ID, name string, value any) model.Event {
	return ev(id, model.AttributeSet, valid, recorded, target, map[string]any{"name": name, "value": value})
}

func TestBitemporalFold(t *testing.T) {
	events := []model.Event{
		ev("e1", model.EntityCreated, day(1), day(1), "req-1", map[string]any{"type": "request"}),
		ev("e2", model.Transitioned, day(2), day(2), "req-1", map[string]any{"to": "in_progress"}),
		// Learned on day 5 that the request was actually done on day 3.
		ev("e3", model.Transitioned, day(3), day(5), "req-1", map[string]any{"to": "done"}),
	}
	if got := Fold(events, at(4, 4)).Position("req-1", "").State; got != "in_progress" {
		t.Errorf("valid on day 4, as known on day 4: got %q, want in_progress", got)
	}
	if got := Fold(events, at(4, 6)).Position("req-1", "").State; got != "done" {
		t.Errorf("valid on day 4, as known on day 6: got %q, want done", got)
	}
	if got := Fold(events, at(2, 6)).Position("req-1", "").State; got != "in_progress" {
		t.Errorf("valid on day 2, as known on day 6: got %q, want in_progress", got)
	}
}

// The order is valid time, causal rank, recorded time, ID (semantics 1.1).
func TestOrderPutsCausesFirst(t *testing.T) {
	effect := set("a", day(2), day(2), "x", "v", "effect")
	effect.Causes = []model.ID{"b"}
	cause := set("b", day(2), day(3), "x", "v", "cause") // same valid time, recorded later
	events := []model.Event{effect, cause}
	Sort(events)
	if events[0].ID != "b" {
		t.Errorf("a cause goes before its effect at the same valid time: got %v first", events[0].ID)
	}
	if got := Fold(events, At{}).Attrs["x"]["v"]; got != "effect" {
		t.Errorf("the effect is applied last: got %v", got)
	}
}

func TestOrderIsTotal(t *testing.T) {
	a := set("a", day(1), day(1), "x", "v", 1)
	b := set("b", day(1), day(1), "x", "v", 2)
	for _, in := range [][]model.Event{{a, b}, {b, a}} {
		Sort(in)
		if in[0].ID != "a" {
			t.Errorf("equal times fall back to the ID: got %v first", in[0].ID)
		}
	}
}

// Same valid time, different values, neither a cause of the other: the
// fold reports it instead of letting the last writer win (semantics 1.2).
func TestSameValidTimeConflict(t *testing.T) {
	a := set("a", day(1), day(1), "x", "owner", "ada")
	b := set("b", day(1), day(2), "x", "owner", "bob")
	s := Fold([]model.Event{a, b}, At{})
	want := []Conflict{{Entity: "x", Slot: "attr:owner", ValidAt: day(1), Events: [2]model.ID{"a", "b"}}}
	if !slices.Equal(s.Conflicts, want) {
		t.Errorf("got %+v, want %+v", s.Conflicts, want)
	}
	if got := Fold([]model.Event{a, b}, At{Known: day(1)}).Conflicts; len(got) != 0 {
		t.Errorf("as known on day 1 there is one write only: got %+v", got)
	}

	caused := b
	caused.Causes = []model.ID{"a"}
	same := set("c", day(1), day(1), "x", "owner", "ada")
	// a -> b is causal and a, c are equal; only c and b compete.
	got := Fold([]model.Event{a, caused, same}, At{}).Conflicts
	if len(got) != 1 || got[0].Events != [2]model.ID{"c", "b"} {
		t.Errorf("a cause and its effect, or equal values, do not conflict: got %+v", got)
	}
}

func TestConflictingTransitions(t *testing.T) {
	events := []model.Event{
		ev("a", model.Transitioned, day(1), day(1), "x", map[string]any{"to": "done"}),
		ev("b", model.Transitioned, day(1), day(1), "x", map[string]any{"to": "cancelled"}),
	}
	if got := Fold(events, At{}).Conflicts; len(got) != 1 || got[0].Slot != "lifecycle:" {
		t.Errorf("got %+v", got)
	}
}

func TestSeed(t *testing.T) {
	s := Fold(model.Seed(day(1)), At{})
	if s.Entities[model.TypeType].Type != model.TypeType {
		t.Error("Type is its own type")
	}
	if s.Entities[model.System].Type != model.TypeActor {
		t.Error("the system actor is an Actor")
	}
	if s.Types[model.TypeActor].Name != "Actor" {
		t.Errorf("types are folded from TypeDefined: got %+v", s.Types)
	}
	if len(Fold(model.Seed(day(2)), at(1, 1)).Entities) != 0 {
		t.Error("nothing exists before the seed")
	}
}

func TestTypeRevisedReplacesDefinition(t *testing.T) {
	v1 := model.TypeDef{ID: "ticket", Name: "Ticket", Kind: model.KindEntity, Version: 1}
	v2 := v1
	v2.Version, v2.Attributes = 2, []model.AttrDef{{Name: "title", Type: model.AttrString}}
	events := []model.Event{
		ev("t1", model.TypeDefined, day(1), day(1), "ticket", map[string]any{"def": v1}),
		ev("t2", model.TypeRevised, day(3), day(3), "ticket", map[string]any{"def": v2}),
	}
	if got := Fold(events, at(2, 9)).Types["ticket"].Version; got != 1 {
		t.Errorf("valid on day 2: got version %d, want 1", got)
	}
	if got := Fold(events, at(4, 2)).Types["ticket"].Version; got != 1 {
		t.Errorf("as known on day 2: got version %d, want 1", got)
	}
	if got := Fold(events, at(4, 4)).Types["ticket"].Version; got != 2 {
		t.Errorf("valid and known on day 4: got version %d, want 2", got)
	}
}
