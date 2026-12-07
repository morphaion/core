# 2026-12-07: The Morph parser, milestones 4 to 6

Plan: `agent-workbench/plans/2026-12-07-morph-parser.md` (all six milestones done). Spec at f71b462 and later.

## What changed

- **Milestone 4** (#1, PR #14): instances of kinds matched by one generic matcher over the compiled patterns
  (`morph/parser/instance.go`), FIRST2 sets on every header, clause, group and kind (`kinds.First`), the file scope
  (`kinds.Scope`), the `source` port with a directory adapter, and `load`, the parser's `Resolver`: packages by import,
  layer rule, cycles, the "not imported, declared by" hint. Expression slots stop before what may follow them.
- **Milestone 5** (#2, PR #17): `example-triager` sorted all 61 errors of the spec run. No parser bug. Filed as
  morphaion/spec#18 (14 findings), #19 (7 gaps), #20 (rule placement). `TestSpecRun` asserts against
  `morph/load/testdata/spec-known-failures.txt`.
- **Milestone 6** (#3, PR #20): `cmd/morph` (`morph parse [-ast] [-packages dir]`) and `.github/workflows/ci.yml`
  (gofmt, vet, staticcheck 2025.1.1, tests over a checked-out spec, parse of the packages). Green on `main`.

## State

- Spec run: 23 of 51 files parse; the other 28 are listed with their spec issues.
- `core-reviewer` ran on each milestone; its rejected findings are noted in the PRs.

## Next

- spec#18: fix the examples (most are slips); each fixed file must leave the known-failures list, or the test fails.
- spec#19: decide the 7 gaps (`/decide`), then the parser follows.
- Not done: a kind by its qualified name (`time.clock`) when two packages share a short name.
- Later plans: name resolution beyond kinds, type checking, `morph check`, compilation to events.
