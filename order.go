package core

import (
	"cmp"
	"slices"
	"time"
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
func (a At) Sees(e Event) bool {
	if !a.Valid.IsZero() && e.ValidAt.After(a.Valid) {
		return false
	}
	return a.Known.IsZero() || !e.RecordedAt.After(a.Known)
}

// Sort puts events in the total order of semantics 1.1:
// (valid time, causal rank, recorded time, ID). The same history always
// sorts, and so replays, the same way.
func Sort(events []Event) {
	rank := causalRanks(events)
	slices.SortFunc(events, func(a, b Event) int {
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
// Causes are acyclic (Log.Record rejects cycles); a cycle in unchecked
// input is cut rather than followed forever.
func causalRanks(events []Event) map[ID]int {
	byID := make(map[ID]Event, len(events))
	for _, e := range events {
		byID[e.ID] = e
	}
	rank := make(map[ID]int, len(events))
	visiting := map[ID]bool{}
	var of func(id ID) int
	of = func(id ID) int {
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

// causes reports whether a is among b's causes, directly or through
// other events in byID.
func causes(byID map[ID]Event, a, b ID) bool {
	seen := map[ID]bool{}
	stack := slices.Clone(byID[b].Causes)
	for len(stack) > 0 {
		id := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if id == a {
			return true
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		stack = append(stack, byID[id].Causes...)
	}
	return false
}
