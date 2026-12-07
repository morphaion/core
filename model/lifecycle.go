package model

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

// Lifecycle is part of a type: a declared tree of states and the
// transitions allowed between them. The transitions form a graph, so a
// lifecycle may branch and loop. A type may carry several independent
// lifecycles; an entity is in exactly one leaf of each, and so in every
// ancestor of that leaf. Spec: model 4.8, semantics 4, 4.1 and 4.2.
type Lifecycle struct {
	Name        string     // "" for the type's unnamed lifecycle, else the field name
	States      []StateDef // the first is the initial state
	Transitions []Transition
}

// StateDef declares a state and its sub-states. The first sub-state is the
// one entered. Names are unique across the whole lifecycle.
type StateDef struct {
	Name string
	Sub  []StateDef
}

// States declares states without sub-states: States("draft", "ready").
func States(names ...string) []StateDef {
	out := make([]StateDef, len(names))
	for i, n := range names {
		out[i] = StateDef{Name: n}
	}
	return out
}

// Nest declares a state with sub-states: Nest("in_progress", States("coding", "review")...).
func Nest(name string, sub ...StateDef) StateDef { return StateDef{Name: name, Sub: sub} }

// Previous as a transition's target returns to the leaf the entity was in
// just before it last entered the transition's source.
const Previous = "previous"

// Transition is one allowed step into To. A chain such as a -> b -> c is
// one Transition per arrow.
type Transition struct {
	From    Source
	To      string        // a state, or Previous
	On      []ID          // fired by whichever of these event types comes first
	After   time.Duration // fired by time spent in the source state
	Guards  []ID          // requirements checked when it starts (axiom 7)
	Roles   []ID          // roles allowed to perform it (axiom 8)
	Durable *Durable      // nil: the transition completes when it starts
}

// Triggered reports whether the system performs the transition by itself,
// on an event or after a time.
func (t Transition) Triggered() bool { return len(t.On) > 0 || t.After > 0 }

// Durable makes a transition take time: it starts, is in flight while the
// entity stays in the source state, then completes or aborts.
type Durable struct {
	CompletesOn []ID          // completes on whichever of these event types comes first
	Does        ID            // or when this step or sub-process completes
	Within      time.Duration // aborts when this limit passes; required
	Holds       []ID          // requirements that must keep holding; a failure aborts
	Else        string        // where an abort lands; "" stays in the source state
}

// Source says where a transition may start: named states, or every state
// but the named ones. A named state includes its sub-states. A wildcard or
// an exclusion never includes the target or anything inside it, so a
// self-loop has to name its state.
type Source struct {
	States []string
	Except bool
}

// From is a source of one or more named states: a or [a, b].
func From(states ...string) Source { return Source{States: states} }

// AnyState is the wildcard source: *.
func AnyState() Source { return Source{Except: true} }

// Except is every state but the named ones: not a, not [a, b].
func Except(states ...string) Source { return Source{States: states, Except: true} }

// match returns the outermost state of path (a leaf and its ancestors,
// outermost first) from which a transition to target may start.
func (s Source) match(path []string, target string) (string, bool) {
	if !s.Except {
		for _, st := range path {
			if slices.Contains(s.States, st) {
				return st, true
			}
		}
		return "", false
	}
	if slices.Contains(path, target) {
		return "", false
	}
	for _, st := range path {
		if slices.Contains(s.States, st) {
			return "", false
		}
	}
	return path[0], true
}

// tree is the derived shape of a lifecycle's states.
type tree struct {
	parent map[string]string
	first  map[string]string // a state's first sub-state
	order  []string          // every state, depth first
}

func (l *Lifecycle) tree() tree {
	t := tree{parent: map[string]string{}, first: map[string]string{}}
	var walk func(parent string, defs []StateDef)
	walk = func(parent string, defs []StateDef) {
		for i, d := range defs {
			t.order = append(t.order, d.Name)
			if parent != "" {
				t.parent[d.Name] = parent
			}
			if i == 0 && parent != "" {
				t.first[parent] = d.Name
			}
			walk(d.Name, d.Sub)
		}
	}
	walk("", l.States)
	return t
}

// path returns the state and its ancestors, outermost first.
func (t tree) path(state string) []string {
	var p []string
	for s := state; s != ""; s = t.parent[s] {
		p = append(p, s)
	}
	slices.Reverse(p)
	return p
}

// enter descends from a state to the leaf it enters.
func (t tree) enter(state string) string {
	for t.first[state] != "" {
		state = t.first[state]
	}
	return state
}

// Initial is the leaf a new entity starts in.
func (l *Lifecycle) Initial() string {
	if l == nil || len(l.States) == 0 {
		return ""
	}
	return l.tree().enter(l.States[0].Name)
}

// Enter returns the leaf a transition into the state lands in.
func (l *Lifecycle) Enter(state string) string { return l.tree().enter(state) }

// In reports whether an entity in the leaf is also in the state: the leaf
// itself or one of its ancestors. It is the meaning of status = state.
func (l *Lifecycle) In(leaf, state string) bool {
	return slices.Contains(l.tree().path(leaf), state)
}

// Entered returns the states an entity enters from outside when it moves
// from one leaf to another, outermost first. Each records its own event.
func (l *Lifecycle) Entered(from, to string) []string {
	t := l.tree()
	left := t.path(from)
	var out []string
	for _, s := range t.path(to) {
		if !slices.Contains(left, s) {
			out = append(out, s)
		}
	}
	if len(out) == 0 { // a self-loop re-enters its own leaf
		out = []string{to}
	}
	return out
}

// Allows returns the transition that leads from a leaf to a state.
func (l *Lifecycle) Allows(from, to string) (Transition, bool) {
	if l == nil {
		return Transition{}, false
	}
	path := l.tree().path(from)
	for _, t := range l.Transitions {
		if t.To == to {
			if _, ok := t.From.match(path, to); ok {
				return t, true
			}
		}
	}
	return Transition{}, false
}

// Terminal reports whether no transition leaves the leaf or any of its
// ancestors.
func (l *Lifecycle) Terminal(leaf string) bool {
	path := l.tree().path(leaf)
	for _, t := range l.Transitions {
		if _, ok := t.From.match(path, t.To); ok {
			return false
		}
	}
	return true
}

// Lifecycle definition errors.
var (
	ErrNoStates        = errors.New("lifecycle has no states")
	ErrDuplicateState  = errors.New("state is declared twice")
	ErrUndeclaredState = errors.New("state is not declared in the lifecycle")
	ErrReservedState   = errors.New("a state may not be called previous")
	ErrTriggeredActor  = errors.New("a transition fired by an event or by time takes no roles or guards")
	ErrDurableWork     = errors.New("a durable transition needs an event or work to complete on")
	ErrDurableLimit    = errors.New("a durable transition needs a time limit")
)

// Validate checks the lifecycle definition and returns every problem
// found, so a misspelled state is an error instead of a new state.
func (l *Lifecycle) Validate() error {
	if len(l.States) == 0 {
		return ErrNoStates
	}
	var errs []error
	order := l.tree().order
	declared := make(map[string]bool, len(order))
	for _, s := range order {
		if declared[s] {
			errs = append(errs, fmt.Errorf("%w: %s", ErrDuplicateState, s))
		}
		if s == Previous {
			errs = append(errs, ErrReservedState)
		}
		declared[s] = true
	}
	known := func(s string) {
		if !declared[s] {
			errs = append(errs, fmt.Errorf("%w: %s", ErrUndeclaredState, s))
		}
	}
	for _, t := range l.Transitions {
		if t.To != Previous {
			known(t.To)
		}
		for _, s := range t.From.States {
			known(s)
		}
		if t.Triggered() && (len(t.Roles) > 0 || len(t.Guards) > 0) {
			errs = append(errs, fmt.Errorf("%w: -> %s", ErrTriggeredActor, t.To))
		}
		if d := t.Durable; d != nil {
			if len(d.CompletesOn) == 0 && d.Does == "" {
				errs = append(errs, fmt.Errorf("%w: -> %s", ErrDurableWork, t.To))
			}
			if d.Within <= 0 {
				errs = append(errs, fmt.Errorf("%w: -> %s", ErrDurableLimit, t.To))
			}
			if d.Else != "" {
				known(d.Else)
			}
		}
	}
	return errors.Join(errs...)
}

// Flight is a durable transition under way.
type Flight struct {
	From, To string
	Started  ID        // the Started event
	Since    time.Time // its valid time
}

// Position is where an entity stands in one lifecycle. While a durable
// transition is in flight, State is still its source leaf.
type Position struct {
	State    string            // the leaf; "" until the first transition: the initial state
	InFlight *Flight           // a durable transition under way, if any
	Before   map[string]string // per state: the leaf the entity left when it last entered it
}

// Move is a transition resolved for one entity: the leaf it leaves, the
// leaf it lands in and the states it enters from outside. It is what a
// Transitioned or Started event records.
type Move struct {
	Transition
	From, To string
	Entered  []string
}

// Payload is the event payload that records the move in the named lifecycle.
func (m Move) Payload(lifecycle string) map[string]any {
	return map[string]any{"lifecycle": lifecycle, "from": m.From, "to": m.To, "entered": m.Entered}
}

// Start errors.
var (
	ErrNotAllowed = errors.New("no transition leads there from the current state")
	ErrInFlight   = errors.New("another transition of this lifecycle is in flight")
	ErrNoPrevious = errors.New("the entity has not entered the source by a transition, so it has no previous state")
)

// CanStart resolves the move of an entity standing at p to the state to,
// which may be Previous. A lifecycle has at most one transition in flight.
func (l *Lifecycle) CanStart(p Position, to string) (Move, error) {
	if p.InFlight != nil {
		return Move{}, ErrInFlight
	}
	tr := l.tree()
	from := p.State
	if from == "" {
		from = l.Initial()
	}
	path := tr.path(from)
	for _, t := range l.Transitions {
		if t.To != to {
			continue
		}
		src, ok := t.From.match(path, to)
		if !ok {
			continue
		}
		leaf := tr.enter(to)
		if to == Previous {
			if leaf, ok = p.Before[src]; !ok {
				return Move{}, fmt.Errorf("%w: %s", ErrNoPrevious, src)
			}
		}
		return Move{Transition: t, From: from, To: leaf, Entered: l.Entered(from, leaf)}, nil
	}
	return Move{}, fmt.Errorf("%w: %s -> %s", ErrNotAllowed, from, to)
}
