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

## Later the same day: parser milestone 2, the kernel parser

- `morph/ast` (typed kernel nodes, kind declarations, a generic `Instance`, `Dump` for goldens) and `morph/parser`
  (recursive descent, LL(2), recovery at the next definition, `Kinds` port with `NoKinds`).
- All 7 standard packages parse. Golden tests (`testdata/*.morph`, `-update`), error and recovery tests, fuzz test.
- Spec findings fixed on the way: reserved words used as a value (`place = module`) and as slot labels (`count`,
  `event`); `kind … : rule` (a kind that takes another's clauses) added to the grammar; `within <path>` allowed, as the
  `sla` example in the language needs; `between: Person, Person` in the theatre example became a set.
- Probe over the examples: 8 of 47 files parse with the kernel alone; the rest stop at the first instance of a kind,
  which is milestone 3 and 4.
- To watch in milestone 4: an `Expr` slot followed by a clause keyword that the expression grammar also knows
  (`within`, `for`, `in`, `not in`) is ambiguous; the matcher has to stop the expression before a clause keyword of
  the kind.

## Later the same day: keywords, layer 3 packages, parser milestone 3

- `morph/keyword`: reserved words, kernel contextual keywords and 14 words reserved for future use as constants;
  `ast.Op` for operators. `exists` became an aggregate (spec 365062a).
- Spec: the layer 3 packages (`process`, `time`, `observe`, `inquiry`) are kind declarations now (cd42d31); all
  eleven packages parse.
- `morph/diag`: the positioned error and error list, shared by the parser and the kinds compiler.
- `morph/kinds` (milestone 3): `Compile(files...) (Set, error)` turns kind declarations into compiled kinds (slots
  resolved to categories, kinds, type references or word choices; places; `: rule` and kind bases), validates them
  (one meaning, bare kinds without places and with a header, no kind named `kind`), and checks LL(2): the headers of a
  kind, the clauses of a kind with the kinds placed inside it, kinds among a rule's clauses, and kinds among a type's
  members. A keyword is preferred to a Name where both may stand. All standard packages pass.
- Names resolve over all compiled files for now (own package first, then a unique short name); scoping by imports is
  milestone 4, together with matching instances.
