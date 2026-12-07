# Hexagonal toolkit

Issue: https://github.com/morphaion/core/issues/21

## Goal

Adding a port, an adapter or a use case follows one path every time, and every adapter is proven against its port's contract, not only against its own tests.

## The shape (written into AGENTS.md)

```
driving adapters        use cases (driving ports)     driven ports          driven adapters
cmd/<app>, adapter/mcp → eventlog.Log, …            → port.EventStore, …   ← adapter/memstore, adapter/<tech>
       └──────────── wired only in the composition root: cmd/<app>/main.go ────────────┘
```

- **Driven port:** an interface in `port`, named after its role (`EventStore`, never `PostgresStore`), small, each method documenting its contract and the axiom it carries; failures as sentinel errors in `port`.
- **Driven adapter:** a package under `adapter/`, translation only: it maps between the port's types and its technology and maps its errors to the port's sentinels. No decisions of the model.
- **Use case (driving port):** an interface in an application package after `port` (today `eventlog`), constructor taking ports, axioms checked before any port is called.
- **Driving adapter:** parses input, calls one use case, renders output. No model logic.
- **Composition root:** `cmd/<app>/main.go` is the only place that names concrete adapters.

## Steps

1. **`port/porttest`**, a test-helper package (imports `testing`, like `testing/fstest`), exported so adapters in other modules (the team layer) can run it too.
   - Checks as a table: `[]Check{Name, Run func(ctx, port.EventStore) error}`; `porttest.EventStore(t, newStore)` runs each as a subtest on a fresh store. Checks return errors instead of calling `t`, so the suite can be tested.
   - `EventStore` checks: append then lookup round-trips every field (ID, type, actor, targets, payload, both times, causes, group, epoch; times compared with `Equal`); a group with a stored ID is refused with `errors.Is(err, port.ErrDuplicate)` and leaves nothing behind (axiom 4); a duplicate inside one call is refused; `Scan` by valid time and by recorded time separately and together (a 2×2 grid, so both "valid at" and "as of" are checked); `Scan` stops when the consumer stops; `Scan` with a cancelled context yields the error; `Lookup` leaves unknown IDs out.
   - Self-test (`porttest_test.go`): three broken stores (not atomic, no duplicate check, ignores recorded time) each fail the check meant to catch them, and `memstore` passes all.
   - `adapter/memstore` runs `porttest.EventStore` and drops the two tests it duplicates.
2. **Skill `/port <role>`**: spec concept and axiom first (`../spec/docs/model.md`), then the interface and sentinels, the contract suite with its self-test, an in-memory reference adapter, the rule row for the architecture test (#18), docs, `core-reviewer`.
3. **Skill `/adapter <port> <technology>`**: dependency check first (a driver or SDK needs a decision in the spec's roadmap: stop and say so), then package, constructor (config struct + collaborators, returns the port), `var _` check, error mapping, the contract suite, integration tests that skip unless `MORPH_TEST_<TECH>` names the infrastructure (and fail when `CI` is set, like `spectest`), docs, `core-reviewer`.
4. **Skill `/use-case <name>`**: the use case interface and its constructor in the application layer, axiom checks before ports, tests with `memstore` and fakes, both "valid at" and "as of" where time matters; then, if asked, the driving adapter and its wiring in `cmd/`.
5. **`core-reviewer`**: a "Hexagon" check after the package order: logic in an adapter, an infrastructure type in a port or in `model` (`sql.*`, `http.*`, driver types, storage tags), a port named after a technology or growing past what one role needs, an adapter error leaking past the port, a concrete adapter named outside `cmd/`, an adapter importing another adapter, a new adapter without the contract suite.
6. **Agent `hexagon-auditor`** (sonnet, read-only, on demand): a map of the whole repository (each port: its methods, its suite, its adapters, which run the suite; each use case and its driving adapters; composition roots), then gaps and leaks with `file:line`. It reports; it does not edit.
7. **Docs**: AGENTS.md gets the shape above (replacing the package bullet's adapter sentence), CLAUDE.md lists the skills and the agent.

## Open questions

1. **Where `porttest` lives.** Proposed `port/porttest`, exported, so outside adapters can prove themselves. Alternative `internal/porttest` keeps it private to this module.
2. **Where new use cases go.** Proposed: one package per area after `port` (`eventlog` today; later for example `request`, `knowledge`), not one large `app` package. This adds rows to the architecture test (#18).
3. **Where driving adapters go.** AGENTS.md already puts MCP under `adapter/`. Proposed: driving adapters in `adapter/<name>` too, and only `main` packages in `cmd/`.

## Gate

`gofmt -l .`, `go vet ./...`, `go test ./...`; then `core-reviewer` on the diff.
