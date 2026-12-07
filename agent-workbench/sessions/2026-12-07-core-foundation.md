# 2026-12-07: Core brought up to the spec; ports and adapters; Go 1.25

Spec commit: morphaion/spec a325672. Plan: `plans/2026-12-07-core-foundation.md`.

## Done

- `Event.Epoch` (required, from `FirstEpoch`); `Validate` also rejects a self-cause.
- `order.go`: `At{Valid, Known}` replaces loose `validAt, asOf`; `Sort` gives the total order of semantics 1.1
  (valid, causal rank, recorded, ID).
- `state.go`: `Fold(events, At)`; `State.Types` folded from `TypeDefined` / `TypeRevised` (`def` payload);
  `State.Conflicts` for same-valid-time conflicts (semantics 1.2) on attributes and lifecycle positions.
- `seed.go`: the bootstrap seed as one group.
- `types.go`: `AttrType`, `TypeDef.Validate` (also validates lifecycles).
- `log.go`: `Log` use case, `NewLog(store) Log`. `Record` checks causes (known, r and v not later, acyclic),
  one recorded time per group, unique IDs, then appends atomically.
- `EventStore` port: `Append`, `Scan` (an iterator), `Lookup`. The in-memory store moved to `adapter/memstore`.
- Go 1.25; gofmt, vet, tests (also `-race`) and golangci-lint clean.

## Next

- Parser: kernel grammar plus kinds read from `../spec/packages`, run on every example.
- Conflicts are reported by the fold but not yet raised as Issues; that needs Issues in the core.
- Group membership across `Record` calls is not checked (a store index by group would do it).
- Still open from before: reaction event names (`T.s`), runtime for `holds`, `within`, `after`.

## Later the same day: packages by role

- Root files moved: `model` (primitives, types, lifecycle, seed, `CausedBy`), `state` (order, fold), `port`
  (ports, `ErrDuplicate`), `eventlog` (`Log`, `New`). `Event.str` became the exported `Event.Text`.
- Lifecycle tests are an external package (`model_test`) because they fold through `state`.

## Later the same day: parser milestone 1, the lexer

- Plan: `plans/2026-12-07-morph-parser.md` (accepted: spec checked out next to core in CI, emoji table by
  `go generate`, packages under `morph/`).
- `morph/token`, `morph/lexer` (all of grammar part B; emoji from a generated Unicode 16.0 table; XID from the
  standard library's categories), `internal/spectest` (finds `../spec` or `MORPH_SPEC`; fails in CI, skips elsewhere).
- Every `.morph` file of the spec now lexes cleanly. The first run found `10y` and `2h30m`, which the grammar did not
  allow; the spec gained calendar units and compound durations (semantics 1.6).
- Not done: NFC normalization of the source (B.1) needs Unicode tables the standard library lacks; source is expected
  in NFC for now.
- Next: milestone 2, the kernel parser.
