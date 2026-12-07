# Plan: a Morph parser, kernel plus kinds read from packages

Status: accepted (2026-12-07); decisions at the end.

## Why now

The spec is written and reviewed by reading only. 40 example files (about 3,000 lines), 7 standard packages and every
"resolved" GAP have never been checked by a machine. The technical review's P1 ("parser and automatic tests") is
still open, and the roadmap lists it as step 4. A parser turns the examples into a test suite: a language change shows
the files it breaks.

## Scope

In: lexing (grammar part B), the kernel (part A), kind declarations (part C.1), instances of kinds matched against
their patterns (part C.2), imports resolved to packages, positions and error recovery, a `morph parse` command, and a
run over every example and package in `../spec`.

Out, each a later plan: name resolution beyond imports and kinds, type checking, `morph check` (consistency, soundness,
LL(2) proofs over packages), compilation to events, `morph fmt`, the language server.

## Shape

Packages by role, as in the rest of the core. `model` does not depend on any of them.

| Package | Role |
|---|---|
| `morph/token` | Token kinds, positions (file, line, column, byte offset) |
| `morph/lexer` | Source to tokens: names (XID and emoji), numbers, quantities (`30m`, `5%`, `100 EUR`), versions, mentions, request IDs, strings with escapes, comments. Keywords are not decided here: a word is a word, and the parser decides from its place (contextual keywords) |
| `morph/ast` | Typed nodes for the kernel (`File`, `Module`, `Import`, `TypeDef`, `ExtendDef`, `EventDef`, `RelationDef`, `RuleDef`, `DeriveDef`, `KindDef`, expressions) and one generic node for every instance of a kind: kind name, header slots by label, clauses, nested instances |
| `morph/kinds` | A kind declaration compiled to a matcher: header patterns, clauses with `once` / `optional` / `many`, places (`in type`, `rule header`, …), slot categories. A `Registry` holds the kinds of the imported packages |
| `morph/parser` | Recursive descent, LL(2), hand-written. Kernel rules directly; at a place where a kind may stand, the next word is looked up in the registry and its matcher drives the parse. Errors carry positions; recovery skips to the next definition, so one file reports all its errors |
| `morph/source` | The port for where packages come from (`PackageSource`: name to file). Adapters: a directory (`../spec/packages`), later a registry |
| `cmd/morph` | `morph parse <files>`: prints errors, or the AST with `-ast` |

The parser and registry come in through constructors as interfaces (`parser.New(registry kinds.Registry) Parser`,
`kinds.NewRegistry(src source.PackageSource) Registry`), per the core's DI rule.

Bootstrap: packages are written in the kernel plus `kind`, so the registry parses them with an empty registry, then
compiles their `kind` declarations. A package that uses another (layer rule) loads it first; a cycle is an error.

## Milestones

1. **Lexer.** All of part B, table tests and a fuzz test (never panics, every byte lands in a token or an error).
2. **Kernel parser.** Part A with typed nodes, golden AST files (`testdata/*.golden`, refreshed with `-update`),
   fuzz test. Parses every file in `../spec/packages`, since packages use the kernel only.
3. **Kinds.** Compile `kind` declarations to matchers; check that headers of one kind differ within two tokens
   (a first, small part of the LL(2) proof of C.1).
4. **Instances and imports.** Match instances by their kind; resolve `import`; report a kind that is used without its
   import and name the package that declares it (the message `morph check` will give).
5. **The examples.** Run on all 40 files. Every failure is either a parser bug, fixed here, or a spec finding: a file
   that does not follow the grammar, or a construct the grammar does not have. Findings go to the spec as fixes or GAPs,
   in the spec repository first.
6. **`morph parse` and CI.** A GitHub Actions job runs vet, tests, lint and the parse over the examples on every push.

Layer 3 packages (`morph.process`, `morph.time`, `morph.observe`, `morph.inquiry`) exist only as grammar part D today.
Milestone 5 needs them as `kind` declarations (roadmap step 5). They are written in the spec repository alongside
milestones 3 and 4; where a pattern cannot express a construct (process flow is the likely one), that is itself a
finding about part C.

## Already found while planning

- The packages write `module morph.lifecycle layer 1 owner …`, but `ModuleDecl` has no `layer`.
- `morph.lifecycle` and `morph.governance` use a kind item `bare`, which `KindItem` does not have.

Both are spec fixes (grammar A.1 and C.1), to be made before milestone 2 accepts the packages.

## Decisions (Ismail, 2026-12-07)

1. **Where CI gets the spec:** the CI job checks out `morphaion/spec` next to `core`, as the workspace does, and tests
   read `../spec` (path overridable by an environment variable). In CI a missing spec fails the tests; it never skips
   them. One source of truth, no copies, no submodule.
2. **Emoji in names (B.2):** a small `Extended_Pictographic` table generated from Unicode's `emoji-data.txt` with
   `go generate` and checked in, so the core stays standard-library only.
3. **Package name:** `morph/...` after the language, with `cmd/morph`.

## Progress

| Milestone | State | Commit |
|---|---|---|
| 1. Lexer | done | 3f44c03 |
| 2. Kernel parser | done; keywords and operators typed in a17124f, future reserved words in b5e2143 | f237f7e |
| 3. Kinds | done; validation and the LL(2) check over all standard packages | b9d7fa3 |
| 4. Instances and imports | done (morphaion/core#1); spec run: 23 of 51 files parse, see `notes/2026-12-07-spec-run-m4.md` | |
| 5. The examples | done (morphaion/core#2): no parser bug; the 28 failing files are tracked in morphaion/spec#18 (14 findings) and #19 (7 gaps), and listed in `morph/load/testdata/spec-known-failures.txt` | |
| 6. `morph parse` and CI | done (morphaion/core#3): `cmd/morph`, CI with gofmt, vet, staticcheck, tests over a checked-out spec, and the parse of the standard packages | |

The layer 3 packages were written in the spec alongside milestone 3 (spec cd42d31); writing them was itself a
finding about part C, as this plan expected.
