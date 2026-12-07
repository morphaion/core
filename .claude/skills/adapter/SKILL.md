---
name: adapter
description: Add a driven adapter for a port of the core - dependency check first, then a package under adapter/, a constructor returning the port, translation only, errors mapped to the port's sentinels, the contract suite from port/porttest, integration tests that skip without their infrastructure, docs and review.
argument-hint: <port> <technology>, e.g. "EventStore postgres"
disable-model-invocation: true
model: inherit
effort: medium
---

# Driven adapter: $ARGUMENTS

An adapter translates between a port and a technology. It makes no decision of the model. The shape is in `AGENTS.md` ("Hexagonal").

1. **The port and its suite.** Read the port in `port/port.go` and its suite in `port/porttest/`. A port without a suite gets one first (`/port`, steps 4 and 5): an adapter is done when it passes the suite, not when its own tests pass.
2. **Dependencies.** The core is standard library only. A driver, SDK or client library needs a decision recorded in `../spec/docs/roadmap.md` first, with its licence checked against Apache 2.0. If there is none: stop, name the library, its licence, maturity and the way out, and ask Ismail. Do not add it to `go.mod`.
3. **Package.** `adapter/<technology>` (or `adapter/<technology><role>` when one technology serves several ports). It imports `model`, `state`, `port` and its technology; never another adapter, never `eventlog` or other use cases.
4. **Constructor.**
   - `func New(cfg Config, ...collaborators) (port.<Port>, error)` (or without the error when nothing can fail). `Config` is a plain struct of what the technology needs (DSN, path, timeout); no globals, no environment reads inside the package. The composition root (`cmd/`) fills it.
   - `var _ port.<Port> = (*impl)(nil)`.
   - Resources it opens are closed by a `Close() error` on the concrete type, reached by the composition root through `io.Closer`, not by widening the port.
5. **Translation only.**
   - Map types both ways in one place (`toRow`/`fromRow`, `encode`/`decode`); everything the suite's round trip checks must survive: times as instants (UTC in storage), IDs, payloads, optional fields. The port promises exact payload values for strings, booleans and nested maps only; numbers are not promised (JSON turns an `int` into a `float64`), so an adapter must not claim more and the core must not rely on more until the spec decides.
   - Map the technology's errors to the port's sentinels with `%w` (a unique-key violation becomes `port.ErrDuplicate`). Never let a driver error type cross the port.
   - Atomicity, ordering and visibility the port promises are the adapter's job (a transaction per `Append`); deciding what may be appended is the core's (`eventlog`).
   - Honour `ctx` on every call that waits.
6. **Tests.**
   - `TestContract`: `porttest.<Port>(t, func(t *testing.T) port.<Port> { ... })` with a fresh, isolated store per check (a new schema, database or temp directory), cleaned with `t.Cleanup`.
   - The infrastructure comes from `MORPH_TEST_<TECH>` (a DSN, an address). Unset: `t.Skip` locally, `t.Fatal` when `CI` is set, like `internal/spectest`.
   - Adapter-only tests for what the suite cannot see (migrations, encoding of a value the port allows but the suite does not cover).
7. **Docs.** A package comment saying what it stores where, and the `MORPH_TEST_<TECH>` variable; the adapter in `AGENTS.md`'s hexagon section only when it brings a new technology.
8. **Gate and review.** `gofmt -l . && go vet ./... && go test ./...` (with the infrastructure, once), then the `core-reviewer` agent. Then `/morphaion:open-pr`.
