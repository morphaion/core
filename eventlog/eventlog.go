// Package eventlog is the core's use case over the event log: it records
// events once the axioms that span events hold, and folds the state back
// at any point.
package eventlog

import (
	"context"
	"errors"
	"fmt"

	"github.com/morphaion/core/model"
	"github.com/morphaion/core/port"
	"github.com/morphaion/core/state"
)

// Log records events and folds the state back.
type Log interface {
	// Record checks every event and appends them as one atomic group.
	Record(ctx context.Context, events ...model.Event) error
	// State folds the state at a point.
	State(ctx context.Context, at state.At) (*state.State, error)
}

// Recording errors.
var (
	ErrUnknownCause       = errors.New("cause is not recorded")
	ErrCauseRecordedLater = errors.New("cause is recorded after its effect")
	ErrCauseValidLater    = errors.New("cause is valid after its effect")
	ErrCausalCycle        = errors.New("causes form a cycle")
	ErrGroupTime          = errors.New("events of one group have different recorded times")
)

type eventLog struct {
	store port.EventStore
}

var _ Log = (*eventLog)(nil)

// New returns a Log over the store.
func New(store port.EventStore) Log { return &eventLog{store: store} }

func (l *eventLog) Record(ctx context.Context, events ...model.Event) error {
	if err := l.check(ctx, events); err != nil {
		return err
	}
	return l.store.Append(ctx, events...)
}

// check enforces the axioms that span events (semantics 1.1 and 1.3) and
// returns every violation found.
func (l *eventLog) check(ctx context.Context, events []model.Event) error {
	var errs []error
	batch := make(map[model.ID]model.Event, len(events))
	groupTime := map[model.ID]model.Event{}
	var wanted []model.ID
	for _, e := range events {
		if err := e.Validate(); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", e.ID, err))
		}
		if _, dup := batch[e.ID]; dup {
			errs = append(errs, fmt.Errorf("%w: %s", port.ErrDuplicate, e.ID))
		}
		batch[e.ID] = e
		if e.Group != nil {
			if first, ok := groupTime[*e.Group]; ok && !first.RecordedAt.Equal(e.RecordedAt) {
				errs = append(errs, fmt.Errorf("%w: %s", ErrGroupTime, *e.Group))
			} else if !ok {
				groupTime[*e.Group] = e
			}
		}
		wanted = append(wanted, e.ID)
		wanted = append(wanted, e.Causes...)
	}
	stored, err := l.store.Lookup(ctx, wanted...)
	if err != nil {
		return err
	}
	for _, e := range events {
		if _, ok := stored[e.ID]; ok {
			errs = append(errs, fmt.Errorf("%w: %s", port.ErrDuplicate, e.ID))
		}
		for _, id := range e.Causes {
			c, ok := batch[id]
			if !ok {
				c, ok = stored[id]
			}
			switch {
			case !ok:
				errs = append(errs, fmt.Errorf("%w: %s <- %s", ErrUnknownCause, e.ID, id))
			case c.RecordedAt.After(e.RecordedAt):
				errs = append(errs, fmt.Errorf("%w: %s <- %s", ErrCauseRecordedLater, e.ID, id))
			case c.ValidAt.After(e.ValidAt):
				errs = append(errs, fmt.Errorf("%w: %s <- %s", ErrCauseValidLater, e.ID, id))
			}
		}
	}
	// Stored events cannot name events that were not yet recorded, so a
	// cycle can only run through the batch.
	for _, e := range events {
		if model.CausedBy(batch, e.ID, e.ID) {
			errs = append(errs, fmt.Errorf("%w: %s", ErrCausalCycle, e.ID))
		}
	}
	return errors.Join(errs...)
}

func (l *eventLog) State(ctx context.Context, at state.At) (*state.State, error) {
	var events []model.Event
	for e, err := range l.store.Scan(ctx, at) {
		if err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return state.Fold(events, at), nil
}
