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
- Packages by role, each importing only the ones before it: `model` (primitives, types, lifecycles, seed), `state` (order and fold), `port` (driven ports), then the use case packages (`eventlog` today). Adapters go in their own packages under `adapter/`, never into `model`, `state` or a use case. The shape is below.
- Collaborators come in as interfaces through constructors, and constructors return the interface, with a compile-time check (`var _ port.EventStore = (*store)(nil)`). Pure computations (`Fold`, `Sort`, `Seed`) stay plain functions.
- Code, comments and commit messages in English.
- The core is Apache 2.0 (`LICENSE`, `NOTICE`; decided in the spec's roadmap, 2026-12-07). A new dependency must have a license compatible with it. Never change the license without Ismail's decision.

## Hexagonal

```
driving adapters          use cases (driving ports)     driven ports          driven adapters
adapter/cli, adapter/mcp → eventlog.Log, …            → port.EventStore, …   ← adapter/memstore, adapter/<tech>
        └─────────── wired only in a composition root: cmd/<app>/main.go ───────────┘
```

- **Driven port:** an interface in `port`, named after its role, never a technology; as small as its role; only core types in its signatures; each method's comment states its contract and the axiom it carries; failures callers must tell apart are sentinel errors in `port`.
- **Contract suite:** every driven port has one in `port/porttest` (`porttest.EventStore(t, newStore)`), with a self-test proving each check catches a broken implementation. Every adapter of the port runs it; an adapter is done when it passes the suite.
- **Driven adapter:** `adapter/<technology>`; translation only: types mapped both ways, technology errors mapped to the port's sentinels with `%w`, configuration passed in as a struct. It imports `model`, `state`, `port` and its technology; never another adapter or a use case.
- **Use case:** one application package per area after `port` (`eventlog`; later, for example, `request`, `knowledge`). An interface named for what the actor does, a constructor taking ports, every axiom checked before a port is called. Clocks, randomness and ID generation come in as ports or values.
- **Driving adapter:** `adapter/<name>` (CLI, MCP, HTTP): parses input, calls a use case through its interface, renders the result. No model decisions. It imports use case packages and `model`; never a driven adapter: it gets the use cases ready-made from the composition root.
- **Composition root:** `cmd/<app>/main.go` is the only place that names concrete adapters; it reads configuration, builds adapters, passes them to use cases, and closes what it opened.
- **Tools:** `/port`, `/adapter` and `/use-case` add each part this way; `core-reviewer` checks a diff against it; `hexagon-auditor` checks the whole repository.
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
