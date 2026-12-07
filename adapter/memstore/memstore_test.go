package memstore_test

import (
	"errors"
	"testing"
	"time"

	"github.com/morphaion/core/adapter/memstore"
	"github.com/morphaion/core/model"
	"github.com/morphaion/core/port"
	"github.com/morphaion/core/state"
)

func event(id model.ID, valid, recorded int) model.Event {
	d := func(n int) time.Time { return time.Date(2026, 12, n, 9, 0, 0, 0, time.UTC) }
	return model.Event{ID: id, Type: model.EntityCreated, Actor: model.System, ValidAt: d(valid), RecordedAt: d(recorded), Epoch: 1}
}

func TestAppendIsAtomic(t *testing.T) {
	s := memstore.New()
	ctx := t.Context()
	if err := s.Append(ctx, event("a", 1, 1)); err != nil {
		t.Fatal(err)
	}
	if err := s.Append(ctx, event("b", 1, 1), event("a", 1, 1)); !errors.Is(err, port.ErrDuplicate) {
		t.Fatalf("got %v, want ErrDuplicate", err)
	}
	if got, _ := s.Lookup(ctx, "b"); len(got) != 0 {
		t.Error("the group was partly applied")
	}
}

func TestScanSeesBothTimes(t *testing.T) {
	s := memstore.New()
	ctx := t.Context()
	_ = s.Append(ctx, event("a", 1, 1), event("b", 1, 3), event("c", 3, 1))
	at := state.At{Valid: time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC), Known: time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)}
	var got []model.ID
	for e, err := range s.Scan(ctx, at) {
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, e.ID)
	}
	if len(got) != 1 || got[0] != "a" {
		t.Errorf("valid on day 2, as known on day 2: got %v, want [a]", got)
	}
}
