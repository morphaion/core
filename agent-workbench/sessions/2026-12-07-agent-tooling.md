# 2026-12-07: Agent tooling, the hexagonal toolkit, a strategy repository

Worked across `core`, `agent-tools` and a new private `strategy` repository, in parallel with other sessions on the
parser and the Morph CLI. Every change went through an issue and a pull request in its own worktree, because the shared
`core/` checkout kept moving between other sessions' branches.

## Done

- **Hooks (core#15, PR #16).** `go-gate.sh` checks only what git tracks or would track; ignored
  `agent-workbench/scratch/` no longer blocks a turn. `go-format-vet.sh` leaves files outside this checkout alone (it
  failed on edits in sibling repositories).
- **commit-guard (agent-tools#9, PR #10).** A `PreToolUse` hook in the `morphaion` plugin (0.2.0) for every Morphaion
  repository: denies Claude attribution in commits and pull requests, `gh pr merge` and force pushes; asks for every
  `git commit` and `git push`, with a warning for a push that updates `main`. Commands are split into segments after
  heredocs and quoted text are blanked. 37 cases in `plugins/morphaion/hooks/test/commit-guard-test.sh`. `open-pr` now
  says plainly: no trailer.
- **Hexagonal toolkit (core#21, PR #23).**
  - `port/porttest`: contract suites as a table of checks, each returning an error, with a self-test of one broken
    implementation per check. `porttest.EventStore` has 8 checks (round trip, atomic group, duplicates, 2×2 of valid
    and recorded time, inclusive bounds, early stop, cancelled context, unknown IDs). `memstore` runs it.
  - The self-test caught two faults in the suite itself: a store that mutates its input fooled the round trip; a store
    that keeps yielding panics the runtime (now reported as a failure).
  - `port.go` states the contract the suite checks: a repeat within one call is a duplicate; payload strings, booleans
    and nested maps round-trip exactly, numbers are not promised; a cancelled context ends a scan.
  - Skills `/port`, `/adapter`, `/use-case`; agent `hexagon-auditor`; a Hexagon check in `core-reviewer`; a Hexagonal
    section in AGENTS.md.
- **Strategy repository** (`morphaion/strategy`, private, first commit straight to `main`): layout (`research/`,
  `market/`, `briefs/`), confidentiality and evidence rules, a decision-brief template, a `researcher` agent, skills
  `/lit-review` and `/voice-of-user`, and `cmd/search` (Go, standard library), one adapter per source behind a
  `Source` interface.

## Decisions

- `porttest` lives in `port/porttest`, exported, so adapters in other modules (the team layer) can run it.
- One use-case package per area after `port`; driving adapters under `adapter/<name>`; only `main` in `cmd/`.
- A driven adapter imports no use case and no other adapter; a driving adapter imports use cases, never a driven
  adapter.
- Research tooling uses official APIs with an honest User-Agent. Reddit, Quora and DBLP refuse scripts; they are reached
  by web search with `site:`, not worked around.
- Strategy content stays out of public repositories without Ismail's yes; decisions are recorded in the spec with
  `/decide`, never in `strategy`.

## Next

- core#18: architecture test (`internal/archtest`). Also restore the blank line before `## Module` in AGENTS.md, lost
  in #21.
- core#19: CI for core (gate, spec checkout with `MORPH_SPEC`, `-race`); then make it a required check on `main`.
- agent-tools#11: CI for agent-tools (commit-guard tests, shellcheck, manifests, version bump).
- A spec finding: how numbers in an event payload survive storage (JSON turns an int into a float64). Needed before
  the first persistent store.
- Ismail: try commit-guard in a new session (a commit must ask; one with a Claude trailer must be denied); add the
  Bash permissions for `cmd/search` and an `S2_API_KEY` in `strategy`. `strategy/main` has no branch protection
  (free plan); commit-guard is its only guard.
- Strategy roles still to build: market-analyst, product-strategist (`/decision-brief`), strategy-critic; first trial
  on the roadmap's open decision on storage.
