// Package memstore is an in-memory EventStore for tests and prototypes.
package memstore

import (
	"context"
	"fmt"
	"iter"
	"sync"

	"github.com/morphaion/core/model"
	"github.com/morphaion/core/port"
	"github.com/morphaion/core/state"
)

type store struct {
	mu     sync.RWMutex
	events []model.Event
	byID   map[model.ID]int
}

var _ port.EventStore = (*store)(nil)

// New returns an empty in-memory store.
func New() port.EventStore { return &store{byID: map[model.ID]int{}} }

// Append stores all events or none, and refuses IDs already stored.
func (s *store) Append(_ context.Context, events ...model.Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	seen := make(map[model.ID]bool, len(events))
	for _, e := range events {
		if _, ok := s.byID[e.ID]; ok || seen[e.ID] {
			return fmt.Errorf("%w: %s", port.ErrDuplicate, e.ID)
		}
		seen[e.ID] = true
	}
	for _, e := range events {
		s.byID[e.ID] = len(s.events)
		s.events = append(s.events, e)
	}
	return nil
}

// Scan yields the events seen at the point, in the order they were stored.
func (s *store) Scan(ctx context.Context, at state.At) iter.Seq2[model.Event, error] {
	return func(yield func(model.Event, error) bool) {
		s.mu.RLock()
		events := s.events[:len(s.events):len(s.events)]
		s.mu.RUnlock()
		for _, e := range events {
			if err := ctx.Err(); err != nil {
				yield(model.Event{}, err)
				return
			}
			if at.Sees(e) && !yield(e, nil) {
				return
			}
		}
	}
}

// Lookup returns the stored events among ids.
func (s *store) Lookup(_ context.Context, ids ...model.ID) (map[model.ID]model.Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[model.ID]model.Event, len(ids))
	for _, id := range ids {
		if i, ok := s.byID[id]; ok {
			out[id] = s.events[i]
		}
	}
	return out, nil
}
