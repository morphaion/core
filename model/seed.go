package model

import "time"

// FirstEpoch is the kernel epoch the system starts in.
const FirstEpoch = 1

// Seed returns the bootstrap events: the Type type (its own type), the
// Actor type and the system actor, as one group recorded by the system
// actor at the given time. Everything else, the standard concepts
// included, is loaded as ordinary events on top. Spec: model 3, bootstrap.
func Seed(at time.Time) []Event {
	group := ID("seed")
	ev := func(id ID, typ ID, target ID, payload map[string]any) Event {
		return Event{
			ID: id, Type: typ, Actor: System, Targets: []ID{target}, Payload: payload,
			ValidAt: at, RecordedAt: at, Group: &group, Epoch: FirstEpoch,
		}
	}
	return []Event{
		ev("seed.1", EntityCreated, TypeType, map[string]any{"type": string(TypeType)}),
		ev("seed.2", TypeDefined, TypeType, map[string]any{"def": TypeDef{ID: TypeType, Name: "Type", Kind: KindEntity, Version: 1}}),
		ev("seed.3", EntityCreated, TypeActor, map[string]any{"type": string(TypeType)}),
		ev("seed.4", TypeDefined, TypeActor, map[string]any{"def": TypeDef{ID: TypeActor, Name: "Actor", Kind: KindEntity, Version: 1}}),
		ev("seed.5", EntityCreated, System, map[string]any{"type": string(TypeActor)}),
	}
}
