package core

import (
	"context"
	"time"
)

// EventStore is the driven port for the immutable event log.
type EventStore interface {
	// Append stores events atomically: all of them or none (axiom 4).
	Append(ctx context.Context, events ...Event) error
	// Load returns events that were valid at or before validAt and
	// recorded at or before asOf. A zero time means "no limit".
	Load(ctx context.Context, validAt, asOf time.Time) ([]Event, error)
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
