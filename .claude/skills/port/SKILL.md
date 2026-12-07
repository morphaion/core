---
name: port
description: Add or change a driven port of the core end to end - the spec concept it serves, a small role-named interface in port, its documented contract and sentinel errors, the contract suite in port/porttest with its self-test, an in-memory reference adapter, the architecture rule, docs and review.
argument-hint: <the role, e.g. "verifier for test results" or "clock">
disable-model-invocation: true
model: inherit
effort: medium
---

# Driven port: $ARGUMENTS

A driven port is what the core needs from the outside world, said in the core's words. The shape is in `AGENTS.md` ("Hexagonal").

1. **Spec first.** Name the concept of `../spec/docs/model.md` (§3 primitives, §4 standard concepts) and the axioms (§5) the port serves. If the spec does not call for it, stop: a port the model does not need is infrastructure leaking in. A gap in the spec goes to `/morphaion:spec-finding`.
2. **Need, not technology.** Write down which use case calls the port and what it asks. Check the existing ports in `port/port.go` first: extend one only if the same role grows, never to save a file.
3. **The interface** in `port`:
   - Named after its role (`EventStore`, `Verifier`, `Clock`), never after a technology or product.
   - As small as its role: one to four methods. Two callers needing different halves means two ports.
   - Only core types in signatures (`model`, `state`, the standard library's `context`, `time`, `iter`): no `sql.*`, `http.*`, `json.RawMessage`, driver or SDK types.
   - `ctx context.Context` first in every method that may wait.
   - Each method's comment states its contract: what it guarantees, which axiom it carries, what it returns for "not found", which sentinel error means what.
   - Failures a caller must tell apart are sentinel errors in `port` (`var ErrX = errors.New(...)`), wrapped with `%w` by adapters.
4. **The contract suite** in `port/porttest/<port>.go`, following `eventstore.go`:
   - `<Port>Checks []Check[port.<Port>]`, one check per clause of the contract, each on a fresh adapter, returning an error instead of calling `t`.
   - `func <Port>(t *testing.T, newP func(*testing.T) port.<Port>)` that runs them.
   - Time-dependent clauses check "valid at" and "as of" apart and together.
   - Expected values are built fresh, never shared with what the adapter is given.
   - **Self-test** in `porttest_test.go`: for every check a broken implementation that it must catch; the test fails if a check has none.
5. **Reference adapter.** An in-memory adapter under `adapter/mem<role>` (like `adapter/memstore`), constructor returning the port, `var _ port.<Port> = (*impl)(nil)`, and one test: `porttest.<Port>(t, ...)`. Its behaviour is specified by the suite, not by its own tests.
6. **Architecture rule.** Add the port's package rules to the architecture test (#18, `internal/archtest`) if it exists; otherwise note it for #18 in the pull request.
7. **Docs.** The port in `AGENTS.md`'s hexagon section when it is a new role; `CLAUDE.md` only if a new workflow comes with it.
8. **Gate and review.** `gofmt -l . && go vet ./... && go test ./...`, then the `core-reviewer` agent. Then `/morphaion:open-pr`.
