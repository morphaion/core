package core

import (
	"context"
	"errors"
	"testing"
	"time"
)

// A ticket that branches, loops and can be marked spam from anywhere
// but closed (spec: language, "Types").
func ticket() *Lifecycle {
	return &Lifecycle{
		States: []string{"open", "in_progress", "waiting", "resolved", "closed", "spam"},
		Transitions: []Transition{
			{From: From("open"), To: "in_progress"},
			{From: From("in_progress"), To: "resolved"},
			{From: From("resolved"), To: "closed"},
			{From: From("in_progress"), To: "waiting"},
			{From: From("waiting"), To: "in_progress"},
			{From: From("in_progress", "waiting"), To: "open"},
			{From: From("resolved"), To: "in_progress", On: []ID{"CustomerReplied", "ReopenRequested"}},
			{From: Except("closed"), To: "spam"},
		},
	}
}

func TestLifecycleSources(t *testing.T) {
	l := ticket()
	cases := []struct {
		from, to string
		want     bool
	}{
		{"open", "in_progress", true},
		{"waiting", "open", true},         // one of a set
		{"in_progress", "open", true},     // one of a set
		{"resolved", "open", false},       // not in the set
		{"waiting", "spam", true},         // every state but closed
		{"closed", "spam", false},         // excluded
		{"spam", "spam", false},           // the target is never its own source
		{"resolved", "in_progress", true}, // a loop back
	}
	for _, c := range cases {
		if _, ok := l.Allows(c.from, c.to); ok != c.want {
			t.Errorf("%s -> %s: got %v, want %v", c.from, c.to, ok, c.want)
		}
	}
}

func TestWildcardAndSelfLoop(t *testing.T) {
	l := &Lifecycle{
		States: []string{"q4", "overtime", "finished"},
		Transitions: []Transition{
			{From: From("q4"), To: "overtime"},
			{From: From("overtime"), To: "overtime"},
			{From: AnyState(), To: "finished"},
		},
	}
	if _, ok := l.Allows("overtime", "overtime"); !ok {
		t.Error("a self-loop that names its state should be allowed")
	}
	if _, ok := l.Allows("finished", "finished"); ok {
		t.Error("a wildcard must not make the target its own source")
	}
	if _, ok := l.Allows("q4", "finished"); !ok {
		t.Error("* -> finished should start in q4")
	}
}

func TestTerminal(t *testing.T) {
	l := ticket()
	if !l.Terminal("spam") {
		t.Error("spam has no way out and should be terminal")
	}
	// The exclusion leaves closed out, so closed stays terminal.
	if !l.Terminal("closed") {
		t.Error("closed should be terminal")
	}
	if l.Terminal("open") {
		t.Error("open should not be terminal")
	}
	l.Transitions = append(l.Transitions, Transition{From: AnyState(), To: "open"})
	if l.Terminal("closed") {
		t.Error("a wildcard reaches terminal states too")
	}
}

func TestValidate(t *testing.T) {
	if err := ticket().Validate(); err != nil {
		t.Fatalf("valid lifecycle rejected: %v", err)
	}
	bad := &Lifecycle{
		States: []string{"draft", "ready", "draft"},
		Transitions: []Transition{
			{From: From("drfat"), To: "ready"}, // misspelled
			{From: From("draft"), To: "ready", On: []ID{"Approved"}, Roles: []ID{"lead"}},
			{From: From("ready"), To: "live", Durable: &Durable{Else: "gone"}},
		},
	}
	err := bad.Validate()
	for _, want := range []error{ErrDuplicateState, ErrUndeclaredState, ErrTriggeredActor, ErrDurableWork, ErrDurableLimit} {
		if !errors.Is(err, want) {
			t.Errorf("missing %v in %v", want, err)
		}
	}
	if err := (&Lifecycle{}).Validate(); !errors.Is(err, ErrNoStates) {
		t.Errorf("got %v, want ErrNoStates", err)
	}
}

func TestCanStart(t *testing.T) {
	l := ticket()
	if _, err := l.CanStart(Position{}, "in_progress"); err != nil {
		t.Errorf("from the initial state: %v", err)
	}
	if _, err := l.CanStart(Position{State: "closed"}, "open"); !errors.Is(err, ErrNotAllowed) {
		t.Errorf("got %v, want ErrNotAllowed", err)
	}
	busy := Position{State: "resolved", InFlight: &Flight{From: "resolved", To: "closed"}}
	if _, err := l.CanStart(busy, "in_progress"); !errors.Is(err, ErrInFlight) {
		t.Errorf("got %v, want ErrInFlight", err)
	}
}

// A durable payout: started on day 2, completed on day 4 but only
// learned on day 6. While in flight the claim stays assessed.
func TestDurableTransitionFold(t *testing.T) {
	store := NewMemStore()
	ctx := context.Background()
	flow := map[string]any{"from": "assessed", "to": "paid"}
	err := store.Append(ctx,
		ev("c1", Transitioned, day(1), day(1), "claim-1", map[string]any{"to": "assessed"}),
		ev("c2", Started, day(2), day(2), "claim-1", flow),
		ev("c3", Transitioned, day(4), day(6), "claim-1", map[string]any{"from": "assessed", "to": "paid"}),
	)
	if err != nil {
		t.Fatal(err)
	}
	all, _ := store.Load(ctx, time.Time{}, time.Time{})

	in := Fold(all, day(5), day(5)).Position("claim-1", "")
	if in.State != "assessed" || in.InFlight == nil || in.InFlight.To != "paid" || in.InFlight.Started != "c2" {
		t.Errorf("valid on day 5, as known on day 5: got %+v, want assessed with paid in flight", in)
	}
	done := Fold(all, day(5), day(7)).Position("claim-1", "")
	if done.State != "paid" || done.InFlight != nil {
		t.Errorf("valid on day 5, as known on day 7: got %+v, want paid", done)
	}
	before := Fold(all, day(1), day(7)).Position("claim-1", "")
	if before.State != "assessed" || before.InFlight != nil {
		t.Errorf("valid on day 1, as known on day 7: got %+v, want assessed, nothing in flight", before)
	}
}

func TestAbortLandsInElseOrStays(t *testing.T) {
	events := []Event{
		ev("a1", Transitioned, day(1), day(1), "parcel-1", map[string]any{"to": "ready"}),
		ev("a2", Started, day(2), day(2), "parcel-1", map[string]any{"from": "ready", "to": "delivered"}),
		ev("a3", Aborted, day(16), day(16), "parcel-1", map[string]any{"from": "ready", "to": "delivered", "else": "lost"}),
		ev("b1", Transitioned, day(1), day(1), "claim-2", map[string]any{"to": "assessed"}),
		ev("b2", Started, day(2), day(2), "claim-2", map[string]any{"from": "assessed", "to": "paid"}),
		ev("b3", Aborted, day(3), day(3), "claim-2", map[string]any{"from": "assessed", "to": "paid"}),
	}
	s := Fold(events, time.Time{}, time.Time{})
	if p := s.Position("parcel-1", ""); p.State != "lost" || p.InFlight != nil {
		t.Errorf("parcel: got %+v, want lost", p)
	}
	if p := s.Position("claim-2", ""); p.State != "assessed" || p.InFlight != nil {
		t.Errorf("claim: got %+v, want back in assessed", p)
	}
}

// An entity is in exactly one state of each of its lifecycles.
func TestNamedLifecyclesAreIndependent(t *testing.T) {
	events := []Event{
		ev("m1", Transitioned, day(1), day(1), "ada", map[string]any{"lifecycle": "mood", "to": "🙂"}),
		ev("m2", Transitioned, day(2), day(2), "ada", map[string]any{"lifecycle": "body", "to": "🤕"}),
	}
	s := Fold(events, time.Time{}, time.Time{})
	if got := s.Position("ada", "mood").State; got != "🙂" {
		t.Errorf("mood: got %q", got)
	}
	if got := s.Position("ada", "body").State; got != "🤕" {
		t.Errorf("body: got %q", got)
	}
}
