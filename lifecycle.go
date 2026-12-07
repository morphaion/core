package core

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

// Lifecycle is part of a type: a declared set of states and the
// transitions allowed between them. The transitions form a graph, so a
// lifecycle may branch and loop. A type may carry several independent
// lifecycles; an entity is in exactly one state of each.
// Spec: model 4.8, semantics 4 and 4.1.
type Lifecycle struct {
	Name        string   // "" for the type's unnamed lifecycle, else the field name
	States      []string // every state; the first is the initial state
	Transitions []Transition
}

// Transition is one allowed step into To. A chain such as a -> b -> c is
// one Transition per arrow.
type Transition struct {
	From    Source
	To      string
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
// but the named ones. A wildcard or an exclusion never includes the
// target, so a self-loop has to name its state.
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

// Includes reports whether a transition to target may start in state.
func (s Source) Includes(state, target string) bool {
	if s.Except {
		return state != target && !slices.Contains(s.States, state)
	}
	return slices.Contains(s.States, state)
}

// Initial is the state a new entity starts in.
func (l *Lifecycle) Initial() string {
	if l == nil || len(l.States) == 0 {
		return ""
	}
	return l.States[0]
}

// Allows returns the transition that leads from one state to another.
func (l *Lifecycle) Allows(from, to string) (Transition, bool) {
	if l == nil {
		return Transition{}, false
	}
	for _, t := range l.Transitions {
		if t.To == to && t.From.Includes(from, to) {
			return t, true
		}
	}
	return Transition{}, false
}

// Terminal reports whether no transition leaves the state.
func (l *Lifecycle) Terminal(state string) bool {
	for _, t := range l.Transitions {
		if t.From.Includes(state, t.To) {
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
	declared := make(map[string]bool, len(l.States))
	for _, s := range l.States {
		if declared[s] {
			errs = append(errs, fmt.Errorf("%w: %s", ErrDuplicateState, s))
		}
		declared[s] = true
	}
	known := func(s string) {
		if !declared[s] {
			errs = append(errs, fmt.Errorf("%w: %s", ErrUndeclaredState, s))
		}
	}
	for _, t := range l.Transitions {
		known(t.To)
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
	Started  ID        // the TransitionStarted event
	Since    time.Time // its valid time
}

// Position is where an entity stands in one lifecycle. While a durable
// transition is in flight, State is still its source state.
type Position struct {
	State    string // "" until the first transition: the initial state
	InFlight *Flight
}

// Start errors.
var (
	ErrNotAllowed = errors.New("no transition leads there from the current state")
	ErrInFlight   = errors.New("another transition of this lifecycle is in flight")
)

// CanStart returns the transition that would move an entity standing at p
// to the state to. A lifecycle has at most one transition in flight.
func (l *Lifecycle) CanStart(p Position, to string) (Transition, error) {
	if p.InFlight != nil {
		return Transition{}, ErrInFlight
	}
	from := p.State
	if from == "" {
		from = l.Initial()
	}
	t, ok := l.Allows(from, to)
	if !ok {
		return Transition{}, fmt.Errorf("%w: %s -> %s", ErrNotAllowed, from, to)
	}
	return t, nil
}
