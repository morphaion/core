# Plan: bring the core up to the spec, ports and adapters, modern Go

Status: done (2026-12-07).

## Direction (from Ismail)

Fix the core, make it modern and shape it the way it should be, before the parser.

## Where the code falls short of the spec

| Spec | Code today |
|---|---|
| Event order `(valid, causal rank, recorded, ID)`, total (semantics 1.1, axiom 17) | Sorted by valid, then recorded; equal keys keep input order |
| Every event carries its kernel epoch (model 3) | No `Epoch` |
| Causes form a DAG; r(cause) <= r(effect), v(cause) <= v(effect) (1.1) | Not checked |
| A group's events share one recorded time (1.3) | Not checked |
| Same-valid-time conflicts are reported, never resolved silently (1.2) | Last one wins silently |
| Bootstrap seed: `Type`, `Actor`, one system actor; types are folded from `TypeDefined` / `TypeRevised` (model 3) | Constants only; no type registry in the state |
| Query coordinates (roadmap, storage): state is folded at a point | `validAt, asOf` passed as two loose times everywhere |

## Shape

- Root package `core`: the hexagon. Primitives, order, the fold, types, lifecycles, ports, and one use case:
  `Log` (`Record`, `State`), built by `NewLog(store EventStore) Log` over the store port. Pure functions stay
  functions (`Fold`, `Seed`).
- `adapter/memstore`: the in-memory `EventStore`, out of the core (core CLAUDE.md: adapters in their own packages).
  `memstore.New() core.EventStore`, with a compile-time check.
- `At{Valid, Known}`: the coordinate a state is folded at. Later dimensions (rules as of, overlay) join it.
- `EventStore`: `Append` (atomic, unique IDs), `Scan(ctx, At) iter.Seq2[Event, error]`, `Lookup(ctx, ids...)`.
  The store stays plain; the core checks the axioms in `Log.Record`.
- Go 1.25: iterators, `cmp.Or` sort keys, `t.Context()` in tests.

## Out of scope here

Parser, Datalog, verifiers, crypto-shredding, renames, reaction event names (`T.s`), runtime for `within` and
`after`. The parser follows as its own plan.
