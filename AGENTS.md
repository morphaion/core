# AGENTS.md

Guidance for AI agents (Claude Code, Codex, Cursor and others) working in this repository. Claude Code reads it through `CLAUDE.md`, which adds what is specific to Claude Code.

## What this is

`morphaion/core` is the Go reference implementation of the Morphaion model. The specification it implements lives in the sibling repository `../spec` (github.com/morphaion/spec). When in doubt about what a concept means, the spec wins; if the code needs the spec to change, say so and change the spec first.

## Read first

1. `../spec/docs/model.md`: the full specification, especially §3 (primitives), §4 (standard concepts) and §5 (axioms)
2. `../spec/docs/roadmap.md`: what is decided and what is open
3. `agent-workbench/sessions/`: handoff notes from earlier sessions, newest first

If `../spec` is not present, read the same files on GitHub.

## Rules that must hold in code

These are axioms from the spec. Never break them.

- Every event has exactly one actor and both timestamps (`Event.Validate`).
- State changes only through events. Events are never updated or deleted; corrections are new events.
- An event group is appended entirely or not at all.
- State is never stored as truth; it is folded from events (bitemporal: valid time and recorded time).
- Collective decisions are derived from individual vote events plus a consensus requirement; there are no multi-actor events.
- Knowledge produced by an agent stays *proposed* until an authorized actor approves it.

## Working here

- Go 1.25+, standard library only. Add a dependency only after it is recorded as a decision in the spec's roadmap.
- Before finishing any change: `gofmt -l . && go vet ./... && go test ./...`
- New behaviour needs a test. Bitemporal behaviour needs a test that checks both "valid at" and "as of".
- Packages by role, each importing only the ones before it: `model` (primitives, types, lifecycles, seed), `state` (order and fold), `port` (driven ports), `eventlog` (use cases). Adapters (stores, verifiers, rule engines, MCP, code hosts, ERP) go in their own packages under `adapter/`, never into `model` or `state`.
- Collaborators come in as interfaces through constructors, and constructors return the interface, with a compile-time check (`var _ port.EventStore = (*store)(nil)`). Pure computations (`Fold`, `Sort`, `Seed`) stay plain functions.
- Code, comments and commit messages in English.
- The core is Apache 2.0 (`LICENSE`, `NOTICE`; decided in the spec's roadmap, 2026-12-07). A new dependency must have a license compatible with it. Never change the license without Ismail's decision.

## Module

`github.com/morphaion/core`. Keep this path; other code will import it.

## Work tracking

Work is tracked in GitHub Issues and the organization board (https://github.com/orgs/morphaion/projects/1; Status: Backlog, To Do, In Progress, In Review, Done, Canceled).

- Every change starts from an issue in this repository. A plan in `agent-workbench/plans/` links its issue, and the issue links the plan.
- Branch `<issue-number>-<short-topic>`; the pull request says `Closes #<n>` and gives the gate results. `main` is protected: changes land only through pull requests, and a maintainer merges.
- Work that is dropped: close the issue as not planned (`gh issue close --reason "not planned"`) with a comment saying why, and set Status to Canceled.
- Work that spans repositories has one issue per repository, linked to each other; the spec issue comes first.

## Agent workbench

Use `agent-workbench/` for anything produced while working that is not product code:

- `plans/`: a plan before a non-trivial change (one file per task)
- `notes/`: findings, benchmarks, design drafts
- `sessions/`: a short handoff note at the end of a working session
- `scratch/`: throwaway files; ignored by git

At the end of a session, write a handoff note in `sessions/` named `YYYY-MM-DD-topic.md`.
