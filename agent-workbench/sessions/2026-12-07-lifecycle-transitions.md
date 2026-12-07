# 2026-12-07: Lifecycles follow the spec (states listed, transitions as a graph, durable)

Spec commit: morphaion/spec 1b77fe4.

## What changed

- `lifecycle.go` (new): `Lifecycle{Name, States, Transitions}`, initial = `States[0]`.
  `Source` (`From`, `AnyState`, `Except`; the target is never its own source),
  `Transition{On, After, Guards, Roles, Durable}`, `Durable{CompletesOn, Does, Within, Holds, Else}`.
  `Validate` (undeclared or duplicate states, triggered with roles/guards, durable without work or
  limit), `Allows`, `Terminal`, `CanStart` (rejects while a transition is in flight).
- `TypeDef.Lifecycle` became `Lifecycles []Lifecycle` (named lifecycles).
- Events `lifecycle.started` and `lifecycle.aborted`; payload `lifecycle`, `from`, `to`, `else`.
- `State.Status` became `State.Positions` with `Position(entity, lifecycle)`: state plus flight.

## Next

- Reaction event names `T.s`, `T.s.started`, `T.s.aborted` (language level) are not mapped yet.
- Evaluating `holds`, firing `within` and `after` need a runtime; none exists yet.
- A `morph` parser that expands chains and sources into `Transition`s.

## Later the same day: nested states and `previous`

Spec commit: morphaion/spec 29b7786.

- `Lifecycle.States` is a tree of `StateDef{Name, Sub}` (`States(...)`, `Nest(...)`). Initial and
  `Enter` descend to the first leaf; `In(leaf, state)` is `status = state`.
- Sources match a leaf or any ancestor; a wildcard or exclusion leaves out the target and its
  sub-states, and excluding a state excludes its sub-states.
- `Entered(from, to)` lists the states entered from outside (one event each at the language level).
- `CanStart` returns a `Move{Transition, From, To, Entered}`; `Move.Payload` is the event payload.
  `Previous` resolves through `Position.Before`, which the fold fills from `entered`.
- Not here: the refinement rule (needs modules and ownership), so it belongs in `morph check`.
