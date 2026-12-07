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
  pkgs["spec/packages/*.morph"] --> parser
  parser -- "kind declarations" --> kinds["kinds.Compile"]
  kinds -- "compiled kinds (Kinds port)" --> parser
```

A package is written in the kernel plus `kind` declarations, so it parses with no kinds known. Its kinds are compiled
and checked, and then drive the parsing of files that import the package.

## Packages

| Package | Role |
|---|---|
| `token` | Token kinds, `Pos` (file, byte offset, line, column), `Token` |
| `keyword` | The kernel's words as constants: 21 reserved words (B.6), the kernel's contextual keywords, and 14 words reserved for future use. `IsReserved`, `IsFuture`, `IsAggregate` |
| `lexer` | Source to tokens. Names follow Unicode identifiers (XID) and may be emoji; numbers, percentages, money (`100 EUR`), durations (`30m`, `2h30m`, `1y6mo`), versions, mentions (`@john_doe`), request IDs, strings with escapes, comments. A word is a word: whether it is a keyword is the parser's decision |
| `ast` | Typed nodes for the kernel (`File`, `Module`, `TypeDef`, `EventDef`, `RelationDef`, `RuleDef`, `DeriveDef`, expressions with `ast.Op`), kind declarations (`KindDef`, patterns), and one generic `Instance` for every instance of a kind. `Dump` prints a tree for golden tests |
| `parser` | Recursive descent with two tokens of lookahead (LL(2)), hand-written. On an error it skips to the next definition, so one run reports every error of a file. Kinds come in through the `Kinds` port |
| `kinds` | `Compile` turns kind declarations into compiled kinds and checks them (below) |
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
- **Constructor injection.** `parser.New(kinds Kinds) Parser` and `lexer.New(file, src) Scanner` return interfaces;
  `kinds.Compile` returns a `Set` interface.

## Tests

- The spec is the test input. `internal/spectest` finds `../spec` (or `MORPH_SPEC`); in CI a missing spec fails the
  tests, elsewhere it skips them.
- Lexer: table tests, every `.morph` file of the spec lexes cleanly, fuzz test.
- Parser: golden trees (`parser/testdata/*.morph` and `.golden`, refreshed with `go test ./morph/parser -update`),
  error and recovery tests, all standard packages parse, fuzz test.
- Kinds: all standard packages compile and pass the LL(2) check; error cases for each rule, including the ambiguity
  the first draft of `morph.process` had.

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
| 4. Instances and imports | planned: `agent-workbench/plans/2026-12-07-morph-instances.md` |
| 5. All spec examples parse | next |
| 6. `morph parse` and CI | next |

Known gaps: source is expected in Unicode NFC (normalization needs tables the standard library lacks); names resolve
over all compiled packages until imports scope them (milestone 4).
