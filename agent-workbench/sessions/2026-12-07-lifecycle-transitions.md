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
