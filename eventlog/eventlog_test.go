package eventlog_test

import (
	"errors"
	"testing"
	"time"

	"github.com/morphaion/core/adapter/memstore"
	"github.com/morphaion/core/eventlog"
	"github.com/morphaion/core/model"
	"github.com/morphaion/core/port"
	"github.com/morphaion/core/state"
)

func day(d int) time.Time { return time.Date(2026, 12, d, 9, 0, 0, 0, time.UTC) }

func event(id model.ID, valid, recorded int, causes ...model.ID) model.Event {
	return model.Event{
		ID: id, Type: model.AttributeSet, Actor: model.System, Targets: []model.ID{"x"},
		Payload: map[string]any{"name": "n", "value": string(id)},
		ValidAt: day(valid), RecordedAt: day(recorded), Causes: causes, Epoch: model.FirstEpoch,
	}
}

func TestRecordAndFold(t *testing.T) {
	log := eventlog.New(memstore.New())
	ctx := t.Context()
	if err := log.Record(ctx, model.Seed(day(1))...); err != nil {
		t.Fatal(err)
	}
	if err := log.Record(ctx, event("e1", 2, 2), event("e2", 3, 5, "e1")); err != nil {
		t.Fatal(err)
	}
	s, err := log.State(ctx, state.At{Valid: day(4), Known: day(4)})
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Attrs["x"]["n"]; got != "e1" {
		t.Errorf("valid on day 4, as known on day 4: got %v, want e1", got)
	}
	s, _ = log.State(ctx, state.At{Valid: day(4), Known: day(5)})
	if got := s.Attrs["x"]["n"]; got != "e2" {
		t.Errorf("valid on day 4, as known on day 5: got %v, want e2", got)
	}
	if s.Entities[model.System].Type != model.TypeActor {
		t.Error("the seed is in the state")
	}
}

func TestRecordChecksCauses(t *testing.T) {
	ctx := t.Context()
	cases := []struct {
		name   string
		events []model.Event
		want   error
	}{
		{"unknown cause", []model.Event{event("a", 1, 1, "nope")}, eventlog.ErrUnknownCause},
		{"cause recorded later", []model.Event{event("a", 1, 2), event("b", 1, 1, "a")}, eventlog.ErrCauseRecordedLater},
		{"cause valid later", []model.Event{event("a", 2, 1), event("b", 1, 1, "a")}, eventlog.ErrCauseValidLater},
		{"cycle", []model.Event{event("a", 1, 1, "b"), event("b", 1, 1, "a")}, eventlog.ErrCausalCycle},
		{"duplicate in batch", []model.Event{event("a", 1, 1), event("a", 1, 1)}, port.ErrDuplicate},
		{"no epoch", []model.Event{func() model.Event { e := event("a", 1, 1); e.Epoch = 0; return e }()}, model.ErrNoEpoch},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			store := memstore.New()
			if err := eventlog.New(store).Record(ctx, c.events...); !errors.Is(err, c.want) {
				t.Fatalf("got %v, want %v", err, c.want)
			}
			if got, _ := store.Lookup(ctx, "a", "b"); len(got) != 0 {
				t.Errorf("a rejected group stores nothing: %v", got)
			}
		})
	}
}

func TestRecordRefusesStoredID(t *testing.T) {
	log := eventlog.New(memstore.New())
	ctx := t.Context()
	if err := log.Record(ctx, event("a", 1, 1)); err != nil {
		t.Fatal(err)
	}
	if err := log.Record(ctx, event("a", 2, 2)); !errors.Is(err, port.ErrDuplicate) {
		t.Errorf("events are immutable: got %v, want ErrDuplicate", err)
	}
}

// A group shares one recorded time, so a query sees all of it or none
// (semantics 1.3).
func TestGroupSharesRecordedTime(t *testing.T) {
	g := model.ID("g")
	a, b := event("a", 1, 1), event("b", 1, 2)
	a.Group, b.Group = &g, &g
	if err := eventlog.New(memstore.New()).Record(t.Context(), a, b); !errors.Is(err, eventlog.ErrGroupTime) {
		t.Errorf("got %v, want ErrGroupTime", err)
	}
}
