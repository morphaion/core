---
name: use-case
description: Add a use case of the core (a driving port) - spec first, an interface in its area's application package with a constructor taking ports, axioms checked before any port is called, tests with in-memory adapters, and if asked its driving adapter (CLI, MCP, HTTP) wired in a composition root under cmd/.
argument-hint: <the use case, e.g. "approve proposed knowledge">
disable-model-invocation: true
model: inherit
effort: medium
---

# Use case: $ARGUMENTS

A use case is what an actor can ask of the core. It holds the model's decisions; ports and adapters only carry them out. The shape is in `AGENTS.md` ("Hexagonal").

1. **Spec first.** Find the behaviour in `../spec/docs/model.md` and `../spec/docs/semantics.md`: who may do it (actor, axiom 8), which events it records, which axioms bind it (one actor and both times; append-only; groups atomic; collective decisions from votes; agent knowledge proposed until approved). If the spec does not say, stop and use `/morphaion:spec-finding`.
2. **Area package.** One application package per area, after `port` in the order (`eventlog` today; later for example `request`, `knowledge`). A new package needs its row in the architecture test (#18, `internal/archtest`) or a note for #18 in the pull request. Never put a use case in `model`, `state`, `port` or an adapter.
3. **The driving port.**
   - An interface named for what the actor does (`Log.Record`, `Knowledge.Approve`), with input and output in core types.
   - `func New(ports ...) <Interface>` taking every collaborator as a port; `var _ <Interface> = (*impl)(nil)`.
   - No clock, random source or ID generator read directly: they come in as ports or as values in the input, so tests and replays stay exact.
4. **Order inside a method.** Validate input and every axiom it touches first (`Event.Validate`, causes known, actor authorized), build all events, then call the driven ports once (one `Append` for one group). A failure before the port call leaves no trace.
5. **Tests**, in the package, with `adapter/memstore` and small fakes of other ports:
   - The happy path, and each refused case with the error the caller sees.
   - Both "valid at" and "as of" whenever the result depends on time.
   - That a refused call stored nothing.
6. **Driving adapter, if asked.** A package under `adapter/<name>` (`adapter/mcp`, `adapter/cli`, `adapter/http`): it parses input into the use case's types, calls one use case through its interface, and renders the result or error. No model decision lives here; if one seems to, it belongs in the use case.
7. **Composition root, if a program is asked.** `cmd/<app>/main.go` only: read configuration (flags, environment), build adapters, pass them to use case constructors, hand the use cases to the driving adapter, close what was opened. It is the only place that names concrete adapters.
8. **Docs, gate and review.** The area in `AGENTS.md`'s hexagon section when it is new; `gofmt -l . && go vet ./... && go test ./...`; the `core-reviewer` agent; then `/morphaion:open-pr`.
