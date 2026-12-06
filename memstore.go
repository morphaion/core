package core

import (
	"context"
	"sync"
	"time"
)

// MemStore is an in-memory EventStore adapter for tests and prototypes.
type MemStore struct {
	mu     sync.RWMutex
	events []Event
	ids    map[ID]bool
}

// NewMemStore returns an empty in-memory store.
func NewMemStore() *MemStore { return &MemStore{ids: map[ID]bool{}} }

// Append validates every event first and stores all of them or none.
func (m *MemStore) Append(_ context.Context, events ...Event) error {
	for _, e := range events {
		if err := e.Validate(); err != nil {
			return err
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, e := range events {
		if m.ids[e.ID] {
			return ErrDuplicate
		}
	}
	for _, e := range events {
		m.ids[e.ID] = true
		m.events = append(m.events, e)
	}
	return nil
}

// Load returns the events visible at validAt as known at asOf.
func (m *MemStore) Load(_ context.Context, validAt, asOf time.Time) ([]Event, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Event, 0, len(m.events))
	for _, e := range m.events {
		if !validAt.IsZero() && e.ValidAt.After(validAt) {
			continue
		}
		if !asOf.IsZero() && e.RecordedAt.After(asOf) {
			continue
		}
		out = append(out, e)
	}
	return out, nil
}
