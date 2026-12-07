# Morphaion core

The reference implementation of [Morphaion](https://github.com/morphaion/spec) in Go: the three primitives, the type system, the ports and a bitemporal state fold.

Morphaion is one formal model for systems that keep changing, shared by people and AI agents.

> Everything is a typed entity, connected to others, changing over time through events produced by actors.

## Status

Early scaffold. It follows version 0.1 of the specification. Nothing here is stable yet.

## What is here

| File | Contents |
|---|---|
| `primitives.go` | `Entity`, `Relation`, `Event`, well-known IDs, event validation |
| `types.go` | Type definitions and relation rules |
| `lifecycle.go` | Lifecycles: a declared tree of states (nested states), transitions from a state, a set, any state or all but some, `previous`, durable transitions, validation and the start check (`CanStart` returns a `Move`) |
| `ports.go` | Driven ports: `EventStore`, `Verifier`, `RuleEngine` |
| `state.go` | `State` and `Fold`: state valid at one time, as known at another, with each entity's position in each lifecycle |
| `memstore.go` | An in-memory `EventStore` that appends a group of events atomically |

## Getting started

```bash
go test ./...
```

Go 1.22 or later. Standard library only.

## Design

The core follows a ports-and-adapters design. It knows only the primitives, the type system and the derivation rules; storage, rule evaluation, verification, discovery and write-back are adapters behind ports. See the [specification](https://github.com/morphaion/spec/blob/main/docs/model.md) and the [white paper](https://github.com/morphaion/spec/blob/main/docs/whitepaper.md).

## License

[Apache 2.0](LICENSE). The specification it implements, [morphaion/spec](https://github.com/morphaion/spec), is licensed per part (text CC BY 4.0, grammar and packages Apache 2.0, examples CC0). Outside contributions will need a contributor license agreement; its text is in preparation.
