// Package port holds the driven ports of the core: the interfaces that
// adapters implement for storage, verification and rule evaluation.
package port

import (
	"context"
	"errors"
	"iter"
	"time"

	"github.com/morphaion/core/model"
	"github.com/morphaion/core/state"
)

// ErrDuplicate is returned when an event ID is already stored. Events are
// immutable: a correction is a new event, never a rewrite.
var ErrDuplicate = errors.New("event ID already exists")

// EventStore is the driven port for the immutable event log. It stays
// plain: the core checks the axioms before it appends (package eventlog).
type EventStore interface {
	// Append stores events atomically, all of them or none (axiom 4),
	// and refuses an ID that is already stored or repeated within the
	// call (ErrDuplicate). Every field round-trips; times as instants,
	// payload values that are strings, booleans or nested maps exactly.
	Append(ctx context.Context, events ...model.Event) error
	// Scan yields the events seen at the point, in any order. A context
	// cancelled before or during the scan ends it with an error that
	// wraps ctx.Err().
	Scan(ctx context.Context, at state.At) iter.Seq2[model.Event, error]
	// Lookup returns the stored events among ids; unknown ids are left out.
	Lookup(ctx context.Context, ids ...model.ID) (map[model.ID]model.Event, error)
}

// Evidence is the result of verifying a requirement.
type Evidence struct {
	Requirement model.ID
	Satisfied   bool
	Source      string // which adapter answered: test runner, metric, approval
	Detail      string
	At          time.Time
}

// Verifier is the driven port behind every kind of requirement
// verification. Adding a new kind never touches the core.
type Verifier interface {
	Kind() string
	Verify(ctx context.Context, requirement model.ID, s *state.State) (Evidence, error)
}

// RuleEngine is the driven port for derivations: status, impact,
// derived issues, conflicts. A Datalog engine is the intended adapter.
type RuleEngine interface {
	Query(ctx context.Context, s *state.State, query string) ([]map[string]any, error)
}
