---
name: morph-construct
description: Add or change a construct of the Morph language end to end - spec first (grammar and language), then lexer, parser and kinds, golden trees, a fuzz case, the spec run and the review. Use when a parser milestone or a spec decision adds or changes syntax.
argument-hint: <the construct, e.g. "compound durations">
disable-model-invocation: true
model: inherit
effort: medium
---

# Morph construct: $ARGUMENTS

The order every parser milestone repeats. The spec decides the syntax; the core follows it.

1. **Spec first.** The construct must be in `../spec/docs/grammar.ebnf` (the source of truth for syntax) and described in `../spec/docs/language.md`, or, for a construct of a standard package, declared as a `kind` in `../spec/packages/`. If it is not, stop: open or point to an issue in morphaion/spec (`/morphaion:spec-finding`, or `/decide` there if Ismail has decided), and wait until it lands. Never invent syntax in core.
2. **Where it lives.** Lexical (part B): `morph/lexer` and `morph/token`. Kernel (part A): `morph/parser` and `morph/ast`. Kinds (part C): `morph/kinds`, and the matcher in `morph/parser`. A new reserved word changes `morph/keyword` and must already be in grammar B.6.
3. **Code.** Recursive descent with two tokens of lookahead; keep LL(2) and say which two tokens decide the new choice. Typed nodes for the kernel; instances of kinds stay the generic `ast.Instance`. Errors say what was expected and what was found, at the token's position.
4. **Tests.**
   - A golden case in `morph/parser/testdata/` (or the package's own testdata) that uses the construct; refresh with `go test ./morph/parser -update` and **read the diff of every `.golden` file** before keeping it.
   - Error cases in the package's table test: the construct written wrong, with the message expected.
   - A seed in the package's fuzz target with the construct in it.
5. **Spec run.** Run the `example-triager` agent. New failures are sorted as it says: a parser bug is fixed now; a spec finding becomes a spec issue.
6. **Docs.** `morph/README.md` when a package's role or a design choice changes; the "found in the spec" list when the run found something.
7. **Gate and review.** `gofmt -l . && go vet ./... && go test ./...`, then the `core-reviewer` agent. Then `/morphaion:open-pr`.
