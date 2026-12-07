package core_test

import (
	"errors"
	"testing"
	"time"

	"github.com/morphaion/core"
	"github.com/morphaion/core/adapter/memstore"
)

func day(d int) time.Time { return time.Date(2026, 12, d, 9, 0, 0, 0, time.UTC) }

func event(id core.ID, valid, recorded int, causes ...core.ID) core.Event {
	return core.Event{
		ID: id, Type: core.AttributeSet, Actor: core.System, Targets: []core.ID{"x"},
		Payload: map[string]any{"name": "n", "value": string(id)},
		ValidAt: day(valid), RecordedAt: day(recorded), Causes: causes, Epoch: core.FirstEpoch,
	}
}

func TestRecordAndFold(t *testing.T) {
	log := core.NewLog(memstore.New())
	ctx := t.Context()
	if err := log.Record(ctx, core.Seed(day(1))...); err != nil {
		t.Fatal(err)
	}
	if err := log.Record(ctx, event("e1", 2, 2), event("e2", 3, 5, "e1")); err != nil {
		t.Fatal(err)
	}
	s, err := log.State(ctx, core.At{Valid: day(4), Known: day(4)})
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Attrs["x"]["n"]; got != "e1" {
		t.Errorf("valid on day 4, as known on day 4: got %v, want e1", got)
	}
	s, _ = log.State(ctx, core.At{Valid: day(4), Known: day(5)})
	if got := s.Attrs["x"]["n"]; got != "e2" {
		t.Errorf("valid on day 4, as known on day 5: got %v, want e2", got)
	}
	if s.Entities[core.System].Type != core.TypeActor {
		t.Error("the seed is in the state")
	}
}

func TestRecordChecksCauses(t *testing.T) {
	ctx := t.Context()
	cases := []struct {
		name   string
		events []core.Event
		want   error
	}{
		{"unknown cause", []core.Event{event("a", 1, 1, "nope")}, core.ErrUnknownCause},
		{"cause recorded later", []core.Event{event("a", 1, 2), event("b", 1, 1, "a")}, core.ErrCauseRecordedLater},
		{"cause valid later", []core.Event{event("a", 2, 1), event("b", 1, 1, "a")}, core.ErrCauseValidLater},
		{"cycle", []core.Event{event("a", 1, 1, "b"), event("b", 1, 1, "a")}, core.ErrCausalCycle},
		{"duplicate in batch", []core.Event{event("a", 1, 1), event("a", 1, 1)}, core.ErrDuplicate},
		{"no epoch", []core.Event{func() core.Event { e := event("a", 1, 1); e.Epoch = 0; return e }()}, core.ErrNoEpoch},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			store := memstore.New()
			if err := core.NewLog(store).Record(ctx, c.events...); !errors.Is(err, c.want) {
				t.Fatalf("got %v, want %v", err, c.want)
			}
			if got, _ := store.Lookup(ctx, "a", "b"); len(got) != 0 {
				t.Errorf("a rejected group stores nothing: %v", got)
			}
		})
	}
}

func TestRecordRefusesStoredID(t *testing.T) {
	log := core.NewLog(memstore.New())
	ctx := t.Context()
	if err := log.Record(ctx, event("a", 1, 1)); err != nil {
		t.Fatal(err)
	}
	if err := log.Record(ctx, event("a", 2, 2)); !errors.Is(err, core.ErrDuplicate) {
		t.Errorf("events are immutable: got %v, want ErrDuplicate", err)
	}
}

// A group shares one recorded time, so a query sees all of it or none
// (semantics 1.3).
func TestGroupSharesRecordedTime(t *testing.T) {
	g := core.ID("g")
	a, b := event("a", 1, 1), event("b", 1, 2)
	a.Group, b.Group = &g, &g
	if err := core.NewLog(memstore.New()).Record(t.Context(), a, b); !errors.Is(err, core.ErrGroupTime) {
		t.Errorf("got %v, want ErrGroupTime", err)
	}
}
