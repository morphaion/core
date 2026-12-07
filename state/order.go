package state

import (
	"cmp"
	"slices"
	"time"

	"github.com/morphaion/core/model"
)

// At is the point a state is folded at: valid at Valid, as known at Known.
// A zero time means no limit. Later query dimensions (rules as of, an
// overlay) join it here. Spec: semantics 1.1; roadmap, open decision on
// storage.
type At struct {
	Valid time.Time
	Known time.Time
}

// Sees reports whether an event belongs to the state at this point.
func (a At) Sees(e model.Event) bool {
	if !a.Valid.IsZero() && e.ValidAt.After(a.Valid) {
		return false
	}
	return a.Known.IsZero() || !e.RecordedAt.After(a.Known)
}

// Sort puts events in the total order of semantics 1.1:
// (valid time, causal rank, recorded time, ID). The same history always
// sorts, and so replays, the same way.
func Sort(events []model.Event) {
	rank := causalRanks(events)
	slices.SortFunc(events, func(a, b model.Event) int {
		return cmp.Or(
			a.ValidAt.Compare(b.ValidAt),
			cmp.Compare(rank[a.ID], rank[b.ID]),
			a.RecordedAt.Compare(b.RecordedAt),
			cmp.Compare(a.ID, b.ID),
		)
	})
}

// causalRanks gives each event one more than the highest rank of its
// causes among the events given; an event without causes there has rank 0.
// Causes are acyclic (eventlog rejects cycles); a cycle in unchecked
// input is cut rather than followed forever.
func causalRanks(events []model.Event) map[model.ID]int {
	byID := make(map[model.ID]model.Event, len(events))
	for _, e := range events {
		byID[e.ID] = e
	}
	rank := make(map[model.ID]int, len(events))
	visiting := map[model.ID]bool{}
	var of func(id model.ID) int
	of = func(id model.ID) int {
		if r, ok := rank[id]; ok {
			return r
		}
		if visiting[id] {
			return 0
		}
		visiting[id] = true
		r := 0
		for _, c := range byID[id].Causes {
			if _, ok := byID[c]; ok {
				r = max(r, of(c)+1)
			}
		}
		delete(visiting, id)
		rank[id] = r
		return r
	}
	for _, e := range events {
		of(e.ID)
	}
	return rank
}
