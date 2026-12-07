package core

import (
	"context"
	"iter"
	"time"
)

// EventStore is the driven port for the immutable event log. It stays
// plain: the core checks the axioms before it appends (Log.Record).
type EventStore interface {
	// Append stores events atomically, all of them or none (axiom 4),
	// and refuses an ID that is already stored (ErrDuplicate).
	Append(ctx context.Context, events ...Event) error
	// Scan yields the events seen at the point, in any order.
	Scan(ctx context.Context, at At) iter.Seq2[Event, error]
	// Lookup returns the stored events among ids; unknown ids are left out.
	Lookup(ctx context.Context, ids ...ID) (map[ID]Event, error)
}

// Evidence is the result of verifying a requirement.
type Evidence struct {
	Requirement ID
	Satisfied   bool
	Source      string // which adapter answered: test runner, metric, approval
	Detail      string
	At          time.Time
}

// Verifier is the driven port behind every kind of requirement
// verification. Adding a new kind never touches the core.
type Verifier interface {
	Kind() string
	Verify(ctx context.Context, requirement ID, state *State) (Evidence, error)
}

// RuleEngine is the driven port for derivations: status, impact,
// derived issues, conflicts. A Datalog engine is the intended adapter.
type RuleEngine interface {
	Query(ctx context.Context, state *State, query string) ([]map[string]any, error)
}
