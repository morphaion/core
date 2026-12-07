# Morphaion core

The reference implementation of [Morphaion](https://github.com/morphaion/spec) in Go: the three primitives, the type system, the ports and a bitemporal state fold.

Morphaion is one formal model for systems that keep changing, shared by people and AI agents.

> Everything is a typed entity, connected to others, changing over time through events produced by actors.

## Status

Early scaffold. It follows version 0.1 of the specification. Nothing here is stable yet.

## What is here

The module is split by role. Each package imports only the ones above it in the table, so the model never depends on infrastructure.

| Package | Contents |
|---|---|
| `model` | The vocabulary: `Entity`, `Relation`, `Event` (with its kernel epoch) and its validation; type definitions; lifecycles (a declared tree of states, transitions from a state, a set, any state or all but some, `previous`, durable transitions, `CanStart` returning a `Move`); the bootstrap `Seed` |
| `state` | `At`, the point a state is folded at (valid time, known time); `Sort`, the total event order (valid time, causal rank, recorded time, ID); `State` and `Fold`: entities, relations, attributes, lifecycle positions, current type definitions and same-valid-time conflicts |
| `port` | Driven ports: `EventStore`, `Verifier`, `RuleEngine` |
| `eventlog` | `Log`, the use case over the store: `Record` checks the axioms that span events (causes, groups, unique IDs) and appends atomically; `State` folds at a point |
| `adapter/memstore` | An in-memory `EventStore` |
| `morph/token`, `morph/keyword` | Tokens and positions; the kernel's reserved words, contextual keywords and words reserved for future use |
| `morph/lexer` | Source to tokens (grammar part B): Unicode names and emoji, quantities, durations, versions, mentions, strings |
| `morph/ast`, `morph/parser` | The syntax tree and a recursive-descent LL(2) parser for the kernel (part A), kind declarations and instances of kinds, with error recovery |
| `morph/kinds` | Kind declarations compiled for matching (part C), the LL(2) check over headers, clauses and nested kinds, and the scope of a file's imports |
| `morph/source`, `morph/load` | Where packages come from (a directory), and loading them by import with the layer rule and cycle check |
| `cmd/morph` | The `morph` command: `morph parse` |
| `morph/diag` | Errors at a source position |

The Morph toolchain is described in [`morph/README.md`](morph/README.md).

```go
log := eventlog.New(memstore.New())
err := log.Record(ctx, model.Seed(now)...)
s, err := log.State(ctx, state.At{Valid: then, Known: now})
```

## Getting started

```bash
go test ./...                                   # with ../spec checked out next to core (or MORPH_SPEC set)
go run ./cmd/morph parse ../spec/examples/chess/game.morph
go run ./cmd/morph parse -ast file.morph        # print the syntax tree
```

Go 1.25 or later. Standard library only. CI (`.github/workflows/ci.yml`) checks out `morphaion/spec` next to `core` and
runs gofmt, vet, staticcheck, the tests (a missing spec fails them) and `morph parse` over the standard packages.

## Design

The core follows a ports-and-adapters design. It knows only the primitives, the type system and the derivation rules; storage, rule evaluation, verification, discovery and write-back are adapters behind ports. See the [specification](https://github.com/morphaion/spec/blob/main/docs/model.md) and the [white paper](https://github.com/morphaion/spec/blob/main/docs/whitepaper.md).

## License

[Apache 2.0](LICENSE). The specification it implements, [morphaion/spec](https://github.com/morphaion/spec), is licensed per part (text CC BY 4.0, grammar and packages Apache 2.0, examples CC0). Outside contributions will need a contributor license agreement; its text is in preparation.
