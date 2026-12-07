package model_test

import (
	"time"

	"errors"
	"slices"
	"testing"

	"github.com/morphaion/core/model"
	"github.com/morphaion/core/state"
)

// A ticket that branches, loops and can be marked spam from anywhere
// but closed (spec: language, "Types").
func ticket() *model.Lifecycle {
	return &model.Lifecycle{
		States: model.States("open", "in_progress", "waiting", "resolved", "closed", "spam"),
		Transitions: []model.Transition{
			{From: model.From("open"), To: "in_progress"},
			{From: model.From("in_progress"), To: "resolved"},
			{From: model.From("resolved"), To: "closed"},
			{From: model.From("in_progress"), To: "waiting"},
			{From: model.From("waiting"), To: "in_progress"},
			{From: model.From("in_progress", "waiting"), To: "open"},
			{From: model.From("resolved"), To: "in_progress", On: []model.ID{"CustomerReplied", "ReopenRequested"}},
			{From: model.Except("closed"), To: "spam"},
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
	l := &model.Lifecycle{
		States: model.States("q4", "overtime", "finished"),
		Transitions: []model.Transition{
			{From: model.From("q4"), To: "overtime"},
			{From: model.From("overtime"), To: "overtime"},
			{From: model.AnyState(), To: "finished"},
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
	l.Transitions = append(l.Transitions, model.Transition{From: model.AnyState(), To: "open"})
	if l.Terminal("closed") {
		t.Error("a wildcard reaches terminal states too")
	}
}

func TestValidate(t *testing.T) {
	if err := ticket().Validate(); err != nil {
		t.Fatalf("valid lifecycle rejected: %v", err)
	}
	bad := &model.Lifecycle{
		States: model.States("draft", "ready", "draft", "previous"),
		Transitions: []model.Transition{
			{From: model.From("drfat"), To: "ready"}, // misspelled
			{From: model.From("draft"), To: "ready", On: []model.ID{"Approved"}, Roles: []model.ID{"lead"}},
			{From: model.From("ready"), To: "live", Durable: &model.Durable{Else: "gone"}},
		},
	}
	err := bad.Validate()
	for _, want := range []error{model.ErrReservedState, model.ErrDuplicateState, model.ErrUndeclaredState, model.ErrTriggeredActor, model.ErrDurableWork, model.ErrDurableLimit} {
		if !errors.Is(err, want) {
			t.Errorf("missing %v in %v", want, err)
		}
	}
	if err := (&model.Lifecycle{}).Validate(); !errors.Is(err, model.ErrNoStates) {
		t.Errorf("got %v, want ErrNoStates", err)
	}
}

func TestCanStart(t *testing.T) {
	l := ticket()
	if _, err := l.CanStart(model.Position{}, "in_progress"); err != nil {
		t.Errorf("from the initial state: %v", err)
	}
	if _, err := l.CanStart(model.Position{State: "closed"}, "open"); !errors.Is(err, model.ErrNotAllowed) {
		t.Errorf("got %v, want ErrNotAllowed", err)
	}
	busy := model.Position{State: "resolved", InFlight: &model.Flight{From: "resolved", To: "closed"}}
	if _, err := l.CanStart(busy, "in_progress"); !errors.Is(err, model.ErrInFlight) {
		t.Errorf("got %v, want ErrInFlight", err)
	}
}

// A durable payout: started on day 2, completed on day 4 but only
// learned on day 6. While in flight the claim stays assessed.
func TestDurableTransitionFold(t *testing.T) {
	flow := map[string]any{"from": "assessed", "to": "paid"}
	all := []model.Event{
		ev("c1", model.Transitioned, day(1), day(1), "claim-1", map[string]any{"to": "assessed"}),
		ev("c2", model.Started, day(2), day(2), "claim-1", flow),
		ev("c3", model.Transitioned, day(4), day(6), "claim-1", map[string]any{"from": "assessed", "to": "paid"}),
	}

	in := state.Fold(all, at(5, 5)).Position("claim-1", "")
	if in.State != "assessed" || in.InFlight == nil || in.InFlight.To != "paid" || in.InFlight.Started != "c2" {
		t.Errorf("valid on day 5, as known on day 5: got %+v, want assessed with paid in flight", in)
	}
	done := state.Fold(all, at(5, 7)).Position("claim-1", "")
	if done.State != "paid" || done.InFlight != nil {
		t.Errorf("valid on day 5, as known on day 7: got %+v, want paid", done)
	}
	before := state.Fold(all, at(1, 7)).Position("claim-1", "")
	if before.State != "assessed" || before.InFlight != nil {
		t.Errorf("valid on day 1, as known on day 7: got %+v, want assessed, nothing in flight", before)
	}
}

func TestAbortLandsInElseOrStays(t *testing.T) {
	events := []model.Event{
		ev("a1", model.Transitioned, day(1), day(1), "parcel-1", map[string]any{"to": "ready"}),
		ev("a2", model.Started, day(2), day(2), "parcel-1", map[string]any{"from": "ready", "to": "delivered"}),
		ev("a3", model.Aborted, day(16), day(16), "parcel-1", map[string]any{"from": "ready", "to": "delivered", "else": "lost"}),
		ev("b1", model.Transitioned, day(1), day(1), "claim-2", map[string]any{"to": "assessed"}),
		ev("b2", model.Started, day(2), day(2), "claim-2", map[string]any{"from": "assessed", "to": "paid"}),
		ev("b3", model.Aborted, day(3), day(3), "claim-2", map[string]any{"from": "assessed", "to": "paid"}),
	}
	s := state.Fold(events, state.At{})
	if p := s.Position("parcel-1", ""); p.State != "lost" || p.InFlight != nil {
		t.Errorf("parcel: got %+v, want lost", p)
	}
	if p := s.Position("claim-2", ""); p.State != "assessed" || p.InFlight != nil {
		t.Errorf("claim: got %+v, want back in assessed", p)
	}
}

// An entity is in exactly one state of each of its lifecycles.
func TestNamedLifecyclesAreIndependent(t *testing.T) {
	events := []model.Event{
		ev("m1", model.Transitioned, day(1), day(1), "ada", map[string]any{"lifecycle": "mood", "to": "🙂"}),
		ev("m2", model.Transitioned, day(2), day(2), "ada", map[string]any{"lifecycle": "body", "to": "🤕"}),
	}
	s := state.Fold(events, state.At{})
	if got := s.Position("ada", "mood").State; got != "🙂" {
		t.Errorf("mood: got %q", got)
	}
	if got := s.Position("ada", "body").State; got != "🤕" {
		t.Errorf("body: got %q", got)
	}
}

// The change lifecycle from the spec (language, "Nested states").
func change() *model.Lifecycle {
	return &model.Lifecycle{
		States: append(model.States("draft", "ready"),
			model.Nest("in_progress", model.States("coding", "review", "testing")...),
			model.StateDef{Name: "verifying"}, model.StateDef{Name: "done"}, model.StateDef{Name: "on_hold"}),
		Transitions: []model.Transition{
			{From: model.From("draft"), To: "ready"},
			{From: model.From("ready"), To: "in_progress"},
			{From: model.From("coding"), To: "review"},
			{From: model.From("review"), To: "testing"},
			{From: model.From("testing"), To: "verifying"},
			{From: model.From("verifying"), To: "done"},
			{From: model.From("review"), To: "coding"},
			{From: model.From("in_progress"), To: "on_hold", Roles: []model.ID{"lead"}},
			{From: model.From("on_hold"), To: model.Previous, Roles: []model.ID{"lead"}},
		},
	}
}

func TestNestedStates(t *testing.T) {
	l := change()
	if err := l.Validate(); err != nil {
		t.Fatalf("valid lifecycle rejected: %v", err)
	}
	if got := l.Enter("in_progress"); got != "coding" {
		t.Errorf("entering in_progress: got %q, want coding", got)
	}
	if !l.In("review", "in_progress") || l.In("verifying", "in_progress") {
		t.Error("status = in_progress should hold in review and not in verifying")
	}
	for _, leaf := range []string{"coding", "review", "testing"} {
		if _, ok := l.Allows(leaf, "on_hold"); !ok {
			t.Errorf("%s -> on_hold should be inherited from in_progress", leaf)
		}
	}
	if _, ok := l.Allows("verifying", "on_hold"); ok {
		t.Error("verifying is not inside in_progress")
	}
	if got := l.Entered("ready", "coding"); !slices.Equal(got, []string{"in_progress", "coding"}) {
		t.Errorf("entered from ready: got %v", got)
	}
	if got := l.Entered("coding", "review"); !slices.Equal(got, []string{"review"}) {
		t.Errorf("a move inside in_progress does not re-enter it: got %v", got)
	}
	if !l.Terminal("done") || l.Terminal("testing") {
		t.Error("done is terminal; testing leaves directly and through in_progress")
	}
}

func TestWildcardLeavesTargetAndItsSubStates(t *testing.T) {
	l := change()
	l.Transitions = append(l.Transitions, model.Transition{From: model.AnyState(), To: "in_progress"})
	if _, ok := l.Allows("review", "in_progress"); ok {
		t.Error("a wildcard must not re-enter a state the entity is already in")
	}
	if _, ok := l.Allows("on_hold", "in_progress"); !ok {
		t.Error("* -> in_progress should start in on_hold")
	}
	l.Transitions = append(l.Transitions, model.Transition{From: model.Except("in_progress"), To: "done"})
	if _, ok := l.Allows("testing", "done"); ok {
		t.Error("not in_progress leaves out its sub-states too")
	}
}

// Put on hold from review, then back: the fold remembers where the entity
// came from, at the valid and recorded times asked for.
func TestPreviousReturnsToWhereItWas(t *testing.T) {
	l := change()
	var events []model.Event
	pos := model.Position{}
	step := func(id string, d int, to string) {
		t.Helper()
		m, err := l.CanStart(pos, to)
		if err != nil {
			t.Fatalf("%s: %v", to, err)
		}
		events = append(events, ev(id, model.Transitioned, day(d), day(d), "chg-1", m.Payload("")))
		pos = state.Fold(events, state.At{}).Position("chg-1", "")
	}
	step("p1", 1, "ready")
	step("p2", 2, "in_progress")
	step("p3", 3, "review")
	step("p4", 4, "on_hold")
	if pos.State != "on_hold" || pos.Before["on_hold"] != "review" {
		t.Fatalf("on hold: got %+v", pos)
	}
	m, err := l.CanStart(pos, model.Previous)
	if err != nil || m.To != "review" {
		t.Fatalf("previous: got %+v, %v, want review", m, err)
	}
	if !slices.Equal(m.Entered, []string{"in_progress", "review"}) {
		t.Errorf("returning enters in_progress again: got %v", m.Entered)
	}
	// The return happened on day 6 but was recorded on day 8.
	ret := ev("p5", model.Transitioned, day(6), day(8), "chg-1", m.Payload(""))
	events = append(events, ret)
	if got := state.Fold(events, at(7, 7)).Position("chg-1", "").State; got != "on_hold" {
		t.Errorf("valid on day 7, as known on day 7: got %q, want on_hold", got)
	}
	if got := state.Fold(events, at(7, 9)).Position("chg-1", "").State; got != "review" {
		t.Errorf("valid on day 7, as known on day 9: got %q, want review", got)
	}
}

func TestPreviousNeedsAnEntry(t *testing.T) {
	l := &model.Lifecycle{
		States:      model.States("on_hold", "active"),
		Transitions: []model.Transition{{From: model.From("on_hold"), To: model.Previous}},
	}
	if _, err := l.CanStart(model.Position{}, model.Previous); !errors.Is(err, model.ErrNoPrevious) {
		t.Errorf("an entity that started on hold has no previous state: got %v", err)
	}
}

func TestBeforeIsNotShared(t *testing.T) {
	events := []model.Event{
		ev("s1", model.Transitioned, day(1), day(1), "x", map[string]any{"from": "a", "to": "b", "entered": []any{"b"}}),
	}
	early := state.Fold(events, state.At{}).Position("x", "")
	events = append(events, ev("s2", model.Transitioned, day(2), day(2), "x", map[string]any{"from": "b", "to": "c", "entered": []string{"c"}}))
	late := state.Fold(events, state.At{}).Position("x", "")
	if early.Before["b"] != "a" || late.Before["c"] != "b" || len(early.Before) != 1 {
		t.Errorf("early %v, late %v", early.Before, late.Before)
	}
}

func day(d int) time.Time { return time.Date(2026, 12, d, 9, 0, 0, 0, time.UTC) }

// at is the point valid on day v, as known on day k.
func at(v, k int) state.At { return state.At{Valid: day(v), Known: day(k)} }

func ev(id string, typ model.ID, valid, recorded time.Time, target model.ID, payload map[string]any) model.Event {
	return model.Event{
		ID: model.ID(id), Type: typ, Actor: model.System,
		Targets: []model.ID{target}, Payload: payload,
		ValidAt: valid, RecordedAt: recorded, Epoch: model.FirstEpoch,
	}
}
