# Morphaion core

The reference implementation of [Morphaion](https://github.com/morphaion/spec) in Go: the three primitives, the type system, the ports and a bitemporal state fold.

Morphaion is one formal model for systems that keep changing, shared by people and AI agents.

> Everything is a typed entity, connected to others, changing over time through events produced by actors.

## Status

Early scaffold. It follows version 0.1 of the specification. Nothing here is stable yet.

## What is here

The root package `core` is the hexagon: the model and its ports, with no infrastructure. Adapters live under `adapter/`.

| File | Contents |
|---|---|
| `primitives.go` | `Entity`, `Relation`, `Event` (with its kernel epoch), well-known IDs, single-event validation |
| `order.go` | `At`, the point a state is folded at (valid time, known time); `Sort`, the total event order (valid time, causal rank, recorded time, ID) |
| `state.go` | `State` and `Fold`: entities, relations, attributes, lifecycle positions, the current type definitions, and same-valid-time conflicts |
| `types.go` | Type definitions, attribute types, relation rules, validation |
| `lifecycle.go` | Lifecycles: a declared tree of states (nested states), transitions from a state, a set, any state or all but some, `previous`, durable transitions, validation and the start check (`CanStart` returns a `Move`) |
| `seed.go` | The bootstrap seed: the `Type` type, the `Actor` type and the system actor |
| `ports.go` | Driven ports: `EventStore`, `Verifier`, `RuleEngine` |
| `log.go` | `Log`, the use case over the store: `Record` checks the axioms that span events (causes, groups, unique IDs) and appends atomically; `State` folds at a point |
| `adapter/memstore` | An in-memory `EventStore` |

```go
log := core.NewLog(memstore.New())
err := log.Record(ctx, core.Seed(now)...)
state, err := log.State(ctx, core.At{Valid: then, Known: now})
```

## Getting started

```bash
go test ./...
```

Go 1.25 or later. Standard library only.

## Design

The core follows a ports-and-adapters design. It knows only the primitives, the type system and the derivation rules; storage, rule evaluation, verification, discovery and write-back are adapters behind ports. See the [specification](https://github.com/morphaion/spec/blob/main/docs/model.md) and the [white paper](https://github.com/morphaion/spec/blob/main/docs/whitepaper.md).

## License

[Apache 2.0](LICENSE). The specification it implements, [morphaion/spec](https://github.com/morphaion/spec), is licensed per part (text CC BY 4.0, grammar and packages Apache 2.0, examples CC0). Outside contributions will need a contributor license agreement; its text is in preparation.
