# morph: the Morph language toolchain

The packages under `morph/` read Morph source: the language in which Morphaion models are written
([`../spec/docs/language.md`](https://github.com/morphaion/spec/blob/main/docs/language.md), grammar in
[`docs/grammar.ebnf`](https://github.com/morphaion/spec/blob/main/docs/grammar.ebnf)). They follow the grammar's
parts: B (lexical), A (the kernel), C (kinds) and D (the standard packages, which live in the spec's `packages/` as
`kind` declarations).

## Pipeline

```mermaid
flowchart LR
  src[".morph source"] --> lexer --> parser --> ast["syntax tree"]
  parser -- "imports (Resolver port)" --> load
  pkgs["spec/packages/*.morph (source port)"] --> load
  load -- "packages, parsed with their own imports" --> kinds["kinds.Compile"]
  kinds -- "scope: the kinds of the imports" --> parser
```

A package is written in the kernel plus `kind` declarations. Once a file's imports are read, the parser asks its
`Resolver` for the kinds they bring; the loader parses each imported package with the scope of its own imports, so a
package may use the kinds of a lower one, compiles the kinds, and returns the file's scope. Instances of those kinds are
then matched against their compiled patterns.

## Packages

| Package | Role |
|---|---|
| `token` | Token kinds, `Pos` (file, byte offset, line, column), `Token` |
| `keyword` | The kernel's words as constants: 21 reserved words (B.6), the kernel's contextual keywords, and 14 words reserved for future use. `IsReserved`, `IsFuture`, `IsAggregate` |
| `lexer` | Source to tokens. Names follow Unicode identifiers (XID) and may be emoji; numbers, percentages, money (`100 EUR`), durations (`30m`, `2h30m`, `1y6mo`), versions, mentions (`@john_doe`), request IDs, strings with escapes, comments. A word is a word: whether it is a keyword is the parser's decision |
| `ast` | Typed nodes for the kernel (`File`, `Module`, `TypeDef`, `EventDef`, `RelationDef`, `RuleDef`, `DeriveDef`, expressions with `ast.Op`), kind declarations (`KindDef`, patterns), and one generic `Instance` for every instance of a kind. `Dump` prints a tree for golden tests |
| `parser` | Recursive descent with two tokens of lookahead (LL(2)), hand-written. On an error it skips to the next definition, so one run reports every error of a file. The kinds a file may use come in through the `Resolver` port; instances are matched by one generic matcher driven by the compiled patterns (`instance.go`) |
| `kinds` | `Compile` turns kind declarations into compiled kinds and checks them (below); every header, clause, group and kind carries its FIRST2 set (`First`) for the matcher. `Scope`: the kinds of a file's imports |
| `source` | Port `PackageSource`: read a package by module name, list all. `source/dir` reads `<module>.morph` from a directory (`../spec/packages`) |
| `load` | The parser's `Resolver`: loads packages by import, once each, checks the layer rule and import cycles, compiles the kinds of the imports' closure, and names the package that declares a kind used without its import |
| `diag` | `Error` at a position and `List`, shared by the parser and the compiler |

## Design choices

- **Contextual keywords.** Only the words that start a kernel definition and the fixed words of expressions are
  reserved. Every keyword of every kind is contextual, so a package never adds a reserved word and a field may still
  be called `by` or `clock`. Where a keyword and a name may both stand, the keyword wins (no state may be called
  `previous`).
- **Words reserved for future use** (`package`, `use`, `export`, `public`, `private`, `let`, `assert`, `scenario`,
  `fact`, `implies`, `xor`, `unknown`, `always`, `eventually`) have no meaning yet; a model that uses one as a name gets
  a clear error now instead of breaking later.
- **LL(2) by construction.** The kernel is LL(2). For kinds, `kinds.Compile` computes the first two tokens of every
  header, clause and nested instance and reports any two that may start alike: the headers of a kind, the clauses of
  a kind with the kinds placed inside it, kinds among a rule's clauses, and kinds among a type's members. This is the
  first part of what `morph check` proves about a package (grammar C.2).
- **Validation of kinds** (grammar C.1): one meaning (`native` or `means`); a bare kind has a header and no place;
  no kind is named `kind` or `internal`; bases (`: rule`, `: other_kind`) do not form a cycle.
- **Standard library only**, as the core requires. The emoji table is generated from Unicode's `emoji-data.txt` with
  `go generate` and checked in.
- **Instances in one pass.** The parser matches an instance by its kind's patterns: the header whose first two tokens
  are the input's, then clauses and nested instances chosen the same way. An expression slot stops before a clause
  keyword it would otherwise swallow (`requires x within 2d`): the matcher passes the parser the first sets of what may
  follow. `once` and `optional` counts are checked here; meaning is `morph check`'s.
- **Imports.** A file may use exactly the kinds of the packages it imports. A kind used without its import is reported
  with the package that declares it (`'clock' is not imported. It is declared by morph.time (layer 3).`). An import
  outside `morph.` that is not a package is a user module: it brings no kinds, and its names are resolved later.
- **Constructor injection.** `parser.New(resolver Resolver) Parser`, `load.New(source.PackageSource) Loader`,
  `dir.New(root)` and `lexer.New(file, src) Scanner` return interfaces; `kinds.Compile` returns a `Set` interface.

## Tests

- The spec is the test input. `internal/spectest` finds `../spec` (or `MORPH_SPEC`); in CI a missing spec fails the
  tests, elsewhere it skips them.
- Lexer: table tests, every `.morph` file of the spec lexes cleanly, fuzz test.
- Parser: golden trees (`parser/testdata/*.morph` and `.golden`, refreshed with `go test ./morph/parser -update`),
  error and recovery tests, all standard packages parse, fuzz test.
- Kinds: all standard packages compile and pass the LL(2) check; error cases for each rule, including the ambiguity
  the first draft of `morph.process` had.
- Load: golden trees of instances written against the standard packages, one file per layer
  (`load/testdata/*.morph`, refreshed with `go test ./morph/load -update`); errors (not imported, unknown clause,
  missing `once`, repeated `optional`, no header, a kind in the wrong place, layer violation, import cycle); every
  standard package loads through its imports; a fuzz test with the packages in scope. `TestSpecRun` parses every
  Morph file of the spec. A file that fails must be listed in `load/testdata/spec-known-failures.txt` with the
  morphaion/spec issues that track it, and a listed file that parses must leave the list. With `-v` it logs every
  error, which is what the `example-triager` agent reads.

## What the toolchain has found in the spec

Running the spec through a machine turned up, and the spec now fixes:

- `10y` and `2h30m` were used but not in the grammar: calendar units and compound durations.
- `module … layer n` and the `bare` kind item were used but not in the grammar.
- Reserved words used as a value (`place = module`) and as slot labels (`count`, `event`).
- A kind that takes another's clauses (`kind requirement : rule`) was used but not in the grammar.
- `within limit of submitted` (a path as the limit) in the language's own `sla` example.
- A field listing two types (`between: Person, Person`) in the theatre example.
- `exists(…)` was used but was not an aggregate.
- Pattern keywords that are reserved words, kind-typed slots written in place, blocks that hold instances only, signed
  number slots, and the `DeclName` category: all used by the packages, none stated in the grammar.
- An LL(2) conflict in the draft of `morph.process` (`first` and a nested `wait`).

## Status

| Milestone | State |
|---|---|
| 1. Lexer | done |
| 2. Kernel parser | done; all 11 standard packages parse |
| 3. Kinds compiled and checked | done; all standard packages pass |
| 4. Instances and imports | done |
| 5. All spec examples parse | done: 23 of 51 files parse; the rest are tracked in morphaion/spec#18 and #19 |
| 6. `morph parse` and CI | done: `cmd/morph`, `.github/workflows/ci.yml` |

Known gaps: source is expected in Unicode NFC (normalization needs tables the standard library lacks); a kind cannot
yet be written by its qualified name (`time.clock`) when two imported packages declare the same short name.
