# 2026-12-07 (evening): Examples follow the grammar (spec#18)

Follows `2026-12-07-morph-parser.md`.

## What changed

- **morphaion/spec#22** (closes spec#18, CI green, waiting for merge): `goal` takes a RequestId; mentions may contain
  hyphens (`@arch-lead`); 14 example slips rewritten within the grammar. Decision recorded in `docs/roadmap.md`.
- **morphaion/core#25** (closes core#24): the lexer reads hyphenated mentions; 18 files leave
  `morph/load/testdata/spec-known-failures.txt`; layer 2 golden writes `goal GOAL-1`. Its CI is **red until
  spec#22 is merged** (core CI reads spec `main`); passes locally against the spec branch.
- Spec run: 41 of 51 files parse (was 23). The 10 left fail only on spec#19 gaps.
- New issues: spec#21 (expression forms the examples reached for, Backlog). spec#19 got a note: `goal C4_AgentContext`
  in `whitepaper/paper.morph` is a goal that is a claim; with `goal RequestId` it has no form yet.

## Resume here

1. After Ismail merges spec#22: re-run core#25's CI (`gh run rerun`), confirm green, then Ismail merges core#25.
2. After both merges: spec#18 and core#24 to Done, delete branches `18-example-grammar`, `24-mention-hyphens`.
3. Commit this note (branch `session-note-spec18`), with consent.
4. Next work, Ismail to choose: spec#19 (7 gaps plus goal-as-claim, each a `/decide`), spec#20 (rule placement),
   spec#21, Backlog spec#6–9 and #14.
5. Possible improvement, proposed not agreed: core CI could read the spec branch of the same name on a pull request,
   so a paired spec change does not turn core red.
