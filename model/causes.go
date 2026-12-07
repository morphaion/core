package model

import "slices"

// CausedBy reports whether cause is among effect's causes, directly or
// through other events in byID.
func CausedBy(byID map[ID]Event, effect, cause ID) bool {
	seen := map[ID]bool{}
	stack := slices.Clone(byID[effect].Causes)
	for len(stack) > 0 {
		id := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if id == cause {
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
