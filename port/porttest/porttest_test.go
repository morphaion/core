package porttest_test

import (
	"context"
	"iter"
	"testing"

	"github.com/morphaion/core/adapter/memstore"
	"github.com/morphaion/core/model"
	"github.com/morphaion/core/port"
	"github.com/morphaion/core/port/porttest"
	"github.com/morphaion/core/state"
)

// The suite proves itself: each broken store breaks one clause of the
// contract, and the check written for that clause must catch it.

// notAtomic stores the events of a group one by one and stops at the first
// duplicate, leaving the ones before it stored.
type notAtomic struct{ port.EventStore }

func (s notAtomic) Append(ctx context.Context, events ...model.Event) error {
	for _, e := range events {
		if err := s.EventStore.Append(ctx, e); err != nil {
			return err
		}
	}
	return nil
}

// noDuplicateCheck stores a group and drops IDs it already has, silently.
type noDuplicateCheck struct{ port.EventStore }

func (s noDuplicateCheck) Append(ctx context.Context, events ...model.Event) error {
	for _, e := range events {
		_ = s.EventStore.Append(ctx, e)
	}
	return nil
}

// ignoresKnown scans by valid time only: it forgets "as of".
type ignoresKnown struct{ port.EventStore }

func (s ignoresKnown) Scan(ctx context.Context, at state.At) iter.Seq2[model.Event, error] {
	return s.EventStore.Scan(ctx, state.At{Valid: at.Valid})
}

// exclusiveBounds misses an event that falls exactly on the point.
type exclusiveBounds struct{ port.EventStore }

func (s exclusiveBounds) Scan(ctx context.Context, at state.At) iter.Seq2[model.Event, error] {
	return func(yield func(model.Event, error) bool) {
		for e, err := range s.EventStore.Scan(ctx, at) {
			if err == nil && (e.ValidAt.Equal(at.Valid) || e.RecordedAt.Equal(at.Known)) {
				continue
			}
			if !yield(e, err) {
				return
			}
		}
	}
}

// dropsPayload loses the payload on the way in, as a careless mapping would.
type dropsPayload struct{ port.EventStore }

func (s dropsPayload) Append(ctx context.Context, events ...model.Event) error {
	for i := range events {
		events[i].Payload = nil
	}
	return s.EventStore.Append(ctx, events...)
}

// keepsYielding ignores the consumer's stop.
type keepsYielding struct{ port.EventStore }

func (s keepsYielding) Scan(ctx context.Context, at state.At) iter.Seq2[model.Event, error] {
	return func(yield func(model.Event, error) bool) {
		for e, err := range s.EventStore.Scan(ctx, at) {
			yield(e, err)
		}
	}
}

// ignoresContext never looks at the context.
type ignoresContext struct{ port.EventStore }

func (s ignoresContext) Scan(_ context.Context, at state.At) iter.Seq2[model.Event, error] {
	return s.EventStore.Scan(context.Background(), at)
}

// lookupInventsEvents answers an unknown ID with an empty event.
type lookupInventsEvents struct{ port.EventStore }

func (s lookupInventsEvents) Lookup(ctx context.Context, ids ...model.ID) (map[model.ID]model.Event, error) {
	got, err := s.EventStore.Lookup(ctx, ids...)
	for _, id := range ids {
		if _, ok := got[id]; !ok {
			got[id] = model.Event{ID: id}
		}
	}
	return got, err
}

func TestEventStoreChecksCatchTheirFault(t *testing.T) {
	broken := []struct {
		check string
		store func() port.EventStore
	}{
		{"RoundTrip", func() port.EventStore { return dropsPayload{memstore.New()} }},
		{"GroupWithStoredIDIsRefusedWhole", func() port.EventStore { return notAtomic{memstore.New()} }},
		{"GroupWithStoredIDIsRefusedWhole", func() port.EventStore { return noDuplicateCheck{memstore.New()} }},
		{"DuplicateInOneCallIsRefused", func() port.EventStore { return noDuplicateCheck{memstore.New()} }},
		{"ScanByValidAndKnown", func() port.EventStore { return ignoresKnown{memstore.New()} }},
		{"ScanBoundsAreInclusive", func() port.EventStore { return exclusiveBounds{memstore.New()} }},
		{"ScanStopsWhenConsumerStops", func() port.EventStore { return keepsYielding{memstore.New()} }},
		{"ScanReportsCancelledContext", func() port.EventStore { return ignoresContext{memstore.New()} }},
		{"LookupLeavesOutUnknownIDs", func() port.EventStore { return lookupInventsEvents{memstore.New()} }},
	}
	checks := map[string]porttest.Check[port.EventStore]{}
	for _, c := range porttest.EventStoreChecks {
		checks[c.Name] = c
	}
	covered := map[string]bool{}
	for _, b := range broken {
		c, ok := checks[b.check]
		if !ok {
			t.Fatalf("no check named %s", b.check)
		}
		covered[b.check] = true
		s := b.store()
		if err := c.Run(t.Context(), s); err == nil {
			t.Errorf("%s passed a store built to break it (%T)", b.check, s)
		}
	}
	for name := range checks {
		if !covered[name] {
			t.Errorf("check %s has no broken store proving it can fail", name)
		}
	}
}
