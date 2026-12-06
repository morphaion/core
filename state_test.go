package core

import (
	"context"
	"errors"
	"testing"
	"time"
)

func day(d int) time.Time { return time.Date(2026, 12, d, 9, 0, 0, 0, time.UTC) }

func ev(id string, typ ID, valid, recorded time.Time, target ID, payload map[string]any) Event {
	return Event{
		ID: ID(id), Type: typ, Actor: System,
		Targets: []ID{target}, Payload: payload,
		ValidAt: valid, RecordedAt: recorded,
	}
}

func TestBitemporalFold(t *testing.T) {
	store := NewMemStore()
	ctx := context.Background()
	err := store.Append(ctx,
		ev("e1", EntityCreated, day(1), day(1), "req-1", map[string]any{"type": "request"}),
		ev("e2", Transitioned, day(2), day(2), "req-1", map[string]any{"to": "in_progress"}),
		// Learned on day 5 that the request was actually done on day 3.
		ev("e3", Transitioned, day(3), day(5), "req-1", map[string]any{"to": "done"}),
	)
	if err != nil {
		t.Fatal(err)
	}
	all, _ := store.Load(ctx, time.Time{}, time.Time{})

	if got := Fold(all, day(4), day(4)).Status["req-1"]; got != "in_progress" {
		t.Errorf("as known on day 4: got %q, want in_progress", got)
	}
	if got := Fold(all, day(4), day(6)).Status["req-1"]; got != "done" {
		t.Errorf("as known on day 6: got %q, want done", got)
	}
}

func TestEventNeedsActor(t *testing.T) {
	e := ev("e1", EntityCreated, day(1), day(1), "x", nil)
	e.Actor = ""
	if err := NewMemStore().Append(context.Background(), e); !errors.Is(err, ErrNoActor) {
		t.Errorf("got %v, want ErrNoActor", err)
	}
}

func TestAppendIsAtomic(t *testing.T) {
	store := NewMemStore()
	ctx := context.Background()
	good := ev("e1", EntityCreated, day(1), day(1), "x", map[string]any{"type": "component"})
	bad := ev("e2", AttributeSet, day(1), day(1), "x", nil)
	bad.Actor = ""
	if err := store.Append(ctx, good, bad); err == nil {
		t.Fatal("expected an error")
	}
	if all, _ := store.Load(ctx, time.Time{}, time.Time{}); len(all) != 0 {
		t.Errorf("group was partly applied: %d events stored", len(all))
	}
}

func TestLifecycleAllows(t *testing.T) {
	l := &Lifecycle{Initial: "draft", Transitions: []Transition{
		{From: "draft", To: "ready"},
		{From: "*", To: "cancelled"},
	}}
	if _, ok := l.Allows("draft", "ready"); !ok {
		t.Error("draft → ready should be allowed")
	}
	if _, ok := l.Allows("ready", "cancelled"); !ok {
		t.Error("any → cancelled should be allowed")
	}
	if _, ok := l.Allows("draft", "done"); ok {
		t.Error("draft → done should not be allowed")
	}
}
