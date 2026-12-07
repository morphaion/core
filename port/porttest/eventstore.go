package porttest

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/morphaion/core/model"
	"github.com/morphaion/core/port"
	"github.com/morphaion/core/state"
)

// EventStore runs the EventStore contract against stores made by newStore,
// a fresh, empty store per check.
func EventStore(t *testing.T, newStore func(*testing.T) port.EventStore) {
	t.Helper()
	run(t, EventStoreChecks, newStore)
}

// EventStoreChecks is the EventStore contract, clause by clause.
var EventStoreChecks = []Check[port.EventStore]{
	{"RoundTrip", roundTrip},
	{"GroupWithStoredIDIsRefusedWhole", groupWithStoredIDIsRefusedWhole},
	{"DuplicateInOneCallIsRefused", duplicateInOneCallIsRefused},
	{"ScanByValidAndKnown", scanByValidAndKnown},
	{"ScanBoundsAreInclusive", scanBoundsAreInclusive},
	{"ScanStopsWhenConsumerStops", scanStopsWhenConsumerStops},
	{"ScanReportsCancelledContext", scanReportsCancelledContext},
	{"LookupLeavesOutUnknownIDs", lookupLeavesOutUnknownIDs},
}

// day returns 9:00 UTC on the given day of December 2026. Whole seconds, so
// a store that keeps less than nanoseconds still round-trips.
func day(n int) time.Time { return time.Date(2026, 12, n, 9, 0, 0, 0, time.UTC) }

// event returns a valid event, valid on day valid and recorded on day recorded.
func event(id model.ID, valid, recorded int) model.Event {
	return model.Event{
		ID: id, Type: model.EntityCreated, Actor: model.System,
		Targets: []model.ID{"e-" + id}, ValidAt: day(valid), RecordedAt: day(recorded), Epoch: 1,
	}
}

// scan collects the IDs a scan at the point yields, sorted.
func scan(ctx context.Context, s port.EventStore, at state.At) ([]model.ID, error) {
	var ids []model.ID
	for e, err := range s.Scan(ctx, at) {
		if err != nil {
			return nil, err
		}
		ids = append(ids, e.ID)
	}
	slices.Sort(ids)
	return ids, nil
}

// roundTripEvents returns new events with every field set. Payload values
// are strings, booleans and nested maps: what every encoding keeps exactly.
func roundTripEvents() []model.Event {
	group := model.ID("g1")
	return []model.Event{
		event("a", 1, 2),
		{
			ID: "b", Type: model.AttributeSet, Actor: "ada",
			Targets:    []model.ID{"e-a", "e-x"},
			Payload:    map[string]any{"name": "status", "value": "open", "nested": map[string]any{"ok": true}},
			ValidAt:    day(3).In(time.FixedZone("CET", 3600)),
			RecordedAt: day(4),
			Causes:     []model.ID{"a"},
			Group:      &group,
			Epoch:      2,
		},
	}
}

func roundTrip(ctx context.Context, s port.EventStore) error {
	// The store gets its own copy, so a store that changes what it is given
	// cannot change what it is compared with.
	if err := s.Append(ctx, roundTripEvents()...); err != nil {
		return fmt.Errorf("append: %w", err)
	}
	got, err := s.Lookup(ctx, "a", "b")
	if err != nil {
		return fmt.Errorf("lookup: %w", err)
	}
	for _, want := range roundTripEvents() {
		e, ok := got[want.ID]
		if !ok {
			return fmt.Errorf("lookup lost %s", want.ID)
		}
		if !sameEvent(e, want) {
			return fmt.Errorf("event %s changed in the store:\n got  %+v\n want %+v", want.ID, e, want)
		}
	}
	return nil
}

// sameEvent compares events field by field; times by instant, not by zone.
func sameEvent(a, b model.Event) bool {
	if !a.ValidAt.Equal(b.ValidAt) || !a.RecordedAt.Equal(b.RecordedAt) {
		return false
	}
	if (a.Group == nil) != (b.Group == nil) || (a.Group != nil && *a.Group != *b.Group) {
		return false
	}
	a.ValidAt, a.RecordedAt, a.Group = time.Time{}, time.Time{}, nil
	b.ValidAt, b.RecordedAt, b.Group = time.Time{}, time.Time{}, nil
	if len(a.Targets) == 0 && len(b.Targets) == 0 {
		a.Targets, b.Targets = nil, nil
	}
	if len(a.Causes) == 0 && len(b.Causes) == 0 {
		a.Causes, b.Causes = nil, nil
	}
	if len(a.Payload) == 0 && len(b.Payload) == 0 {
		a.Payload, b.Payload = nil, nil
	}
	return reflect.DeepEqual(a, b)
}

// Axiom 4: a group is appended entirely or not at all.
func groupWithStoredIDIsRefusedWhole(ctx context.Context, s port.EventStore) error {
	if err := s.Append(ctx, event("a", 1, 1)); err != nil {
		return fmt.Errorf("append: %w", err)
	}
	err := s.Append(ctx, event("b", 1, 1), event("a", 1, 1))
	if !errors.Is(err, port.ErrDuplicate) {
		return fmt.Errorf("appending a stored ID: got %v, want ErrDuplicate", err)
	}
	got, err := s.Lookup(ctx, "b")
	if err != nil {
		return fmt.Errorf("lookup: %w", err)
	}
	if len(got) != 0 {
		return errors.New("a refused group was partly stored (axiom 4)")
	}
	return nil
}

func duplicateInOneCallIsRefused(ctx context.Context, s port.EventStore) error {
	err := s.Append(ctx, event("a", 1, 1), event("a", 2, 2))
	if !errors.Is(err, port.ErrDuplicate) {
		return fmt.Errorf("one ID twice in a call: got %v, want ErrDuplicate", err)
	}
	if got, _ := s.Lookup(ctx, "a"); len(got) != 0 {
		return errors.New("a refused group was partly stored (axiom 4)")
	}
	return nil
}

// Bitemporal: every combination of valid and recorded time, checked "valid
// at" and "as of" apart and together.
func scanByValidAndKnown(ctx context.Context, s port.EventStore) error {
	// early/late in valid time × early/late in recorded time
	if err := s.Append(ctx, event("ee", 1, 1), event("el", 1, 5), event("le", 5, 1), event("ll", 5, 5)); err != nil {
		return fmt.Errorf("append: %w", err)
	}
	cases := []struct {
		name string
		at   state.At
		want []model.ID
	}{
		{"everything", state.At{}, []model.ID{"ee", "el", "le", "ll"}},
		{"valid at day 3", state.At{Valid: day(3)}, []model.ID{"ee", "el"}},
		{"as of day 3", state.At{Known: day(3)}, []model.ID{"ee", "le"}},
		{"valid at day 3, as of day 3", state.At{Valid: day(3), Known: day(3)}, []model.ID{"ee"}},
		{"valid at day 9, as of day 9", state.At{Valid: day(9), Known: day(9)}, []model.ID{"ee", "el", "le", "ll"}},
	}
	for _, c := range cases {
		got, err := scan(ctx, s, c.at)
		if err != nil {
			return fmt.Errorf("%s: %w", c.name, err)
		}
		if !slices.Equal(got, c.want) {
			return fmt.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
	return nil
}

func scanBoundsAreInclusive(ctx context.Context, s port.EventStore) error {
	if err := s.Append(ctx, event("a", 2, 3)); err != nil {
		return fmt.Errorf("append: %w", err)
	}
	got, err := scan(ctx, s, state.At{Valid: day(2), Known: day(3)})
	if err != nil {
		return err
	}
	if !slices.Equal(got, []model.ID{"a"}) {
		return fmt.Errorf("an event valid and recorded exactly at the point: got %v, want [a]", got)
	}
	return nil
}

func scanStopsWhenConsumerStops(ctx context.Context, s port.EventStore) (err error) {
	if err := s.Append(ctx, event("a", 1, 1), event("b", 1, 1), event("c", 1, 1)); err != nil {
		return fmt.Errorf("append: %w", err)
	}
	// The assertion is the runtime's: it panics when an iterator yields
	// after its consumer stopped. The check turns that into a failure.
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("scan kept yielding after the consumer stopped: %v", r)
		}
	}()
	for _, err := range s.Scan(ctx, state.At{}) {
		if err != nil {
			return err
		}
		break
	}
	return nil
}

func scanReportsCancelledContext(ctx context.Context, s port.EventStore) error {
	if err := s.Append(ctx, event("a", 1, 1)); err != nil {
		return fmt.Errorf("append: %w", err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	for _, err := range s.Scan(cancelled, state.At{}) {
		if errors.Is(err, context.Canceled) {
			return nil
		}
	}
	return errors.New("scan with a cancelled context did not yield context.Canceled")
}

func lookupLeavesOutUnknownIDs(ctx context.Context, s port.EventStore) error {
	if err := s.Append(ctx, event("a", 1, 1)); err != nil {
		return fmt.Errorf("append: %w", err)
	}
	got, err := s.Lookup(ctx, "a", "missing")
	if err != nil {
		return fmt.Errorf("lookup: %w", err)
	}
	if _, ok := got["missing"]; ok || len(got) != 1 {
		return fmt.Errorf("lookup of [a missing]: got %d events, want only a", len(got))
	}
	return nil
}
