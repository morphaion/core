# Plan: parser milestone 4, instances of kinds and imports

Status: done (2026-12-07), morphaion/core#1. Follows `2026-12-07-morph-parser.md`, milestones 1 to 3 done. Spec run: `notes/2026-12-07-spec-run-m4.md`.

## Goal

A file that imports packages parses completely: every instance of a kind is matched against the kind's compiled
patterns, at every place the grammar allows one, and the kinds a file may use are exactly those of its imports. A kind
used without its import is reported with the package that declares it:

```
pumps.morph:11: 'clock' is not imported. It is declared by morph.time (layer 3).
```

Done when the instance goldens pass, every standard package loads through its own imports, and the run over the 47
spec files is recorded (how many parse, and why the others fail). Fixing those failures is milestone 5.

## Shape

| Package | Role | New or changed |
|---|---|---|
| `morph/source` | Port `PackageSource`: `Read(module) (path, src, error)` and `List() ([]string, error)` | new |
| `morph/source/dir` | Adapter: a directory of `<module>.morph` files (`../spec/packages`) | new |
| `morph/load` | Loads packages by import, in layer order, and returns the scope of a file | new |
| `morph/kinds` | `Scope`: the kinds of a set of imports, by place and by container | changed |
| `morph/parser` | Matches instances; asks a `Resolver` for the scope once the imports are read | changed |
| `morph/ast` | `Instance` gets the resolved kind, the header used, clauses and nested instances | changed |

Dependencies point one way: `kinds` imports no parser; `parser` imports `kinds` (it matches compiled kinds); `load`
imports `parser`, `kinds` and `source`. The parser and the loader come in as interfaces through constructors, with
compile-time checks.

### Loading packages

`load.New(src source.PackageSource) Loader`, `Loader.Scope(ctx, imports) (kinds.Scope, error)`.

- A package is parsed with the scope of its own imports, so a package may write instances of a lower package's kinds.
  Loaded packages are cached by module name.
- Layer rule (language 2.1): a package imports only packages of its own layer or a lower one. A cycle is an error that
  names the cycle.
- `kinds.Compile` takes the files of the closure of the imports, so names resolve only among imported packages:
  the kind's own package, then the imports. An ambiguous short name has to be written in full (`time.clock`).
- For the "not imported" hint, the loader indexes the kind names of every package that `List` returns, lazily, only
  when a name is not found.

### The parser's port

`parser.Kinds` (`At(place, name) bool`) becomes:

```go
// Resolver gives the kinds a file may use, once its imports are known.
type Resolver interface {
	Scope(imports []*ast.Import) (kinds.Scope, error)
}

// in morph/kinds
type Scope interface {
	At(place ast.PlaceKind, name string) *Kind // a kind written at a place of the kernel
	Inside(container *Kind, name string) *Kind // a kind written inside an instance
	Declaring(name string) (module string, layer int, ok bool) // for the "not imported" hint
}
```

`parser.New(resolver Resolver) Parser`. `NoKinds` stays as the resolver with an empty scope (packages, tests).

### Matching an instance

One generic matcher, driven by the compiled patterns:

- **Header:** the header whose first two tokens match (milestone 3 guarantees at most one). The FIRST2 sets computed
  for the LL(2) check are exported from `kinds` and computed once per kind, not per instance.
- **Body:** `{ … }`, or with `body inline` the items that follow. An item is a clause or an instance of a kind placed
  inside this kind, chosen by its first two tokens; the body ends at the first token that starts neither.
- **Slots by category:** the parser's own functions (`expr`, `path`, `qname`, `actor`, literals); `Block` is one
  instance or several in braces, of the kinds placed in the slot's owner; a kind-typed slot is an instance written in
  place (a bare kind without its name); a choice takes one of its words; a list repeats with commas.
- **Groups:** `?`, `*` and `+` are entered while the next two tokens match the group's first set.
- **Counts:** a `once` clause must appear exactly once, an `optional` one at most once. These are structural, so the
  parser reports them.
- **Places in the kernel:** the parser already asks at module level, among type members, after a field, as a field's
  type and among rule clauses. Added: type header (`tagged`), event header (`sealed`, `visible to`) and rule header
  (`satisfies`).

### The expression risk (from milestone 2)

An `Expr` slot is greedy. A clause keyword that the expression grammar also uses (`within`, `for`, `in`, `not in`,
`of`) would be swallowed. The matcher passes a stop set to the expression parser: the keywords that, with their next
token, start a clause or nested item of the current instance or the pattern item that follows. The binary and
temporal loops do not consume an operator in the stop set. Tests cover `requires x` followed by `within`, and `when`
followed by `for each`.

### The tree

```go
type Instance struct {
	At      token.Pos
	Kind    QName          // as written
	Full    string         // the resolved kind, module-qualified
	Header  int            // which header matched
	Slots   []SlotValue    // the header's slots, by label
	Clauses []*ClauseValue // in source order; a keyword-only clause has no slots
	Nested  []*Instance
}
```

A slot in a repeated group or a list collects every value. A value is a kernel node: an expression, a path, a name, a
literal, or a nested `*Instance`.

## Tests

- Goldens: `testdata/instances/*.morph` written against the real standard packages, one per layer, covering every
  kind of every package at least once.
- Errors: not imported (with the hint), unknown clause, missing `once`, repeated `optional`, a header that matches
  nothing, a layer violation, an import cycle.
- Spec run: every package loads through its imports; the 47 files are parsed and the result is logged, not asserted
  (asserting comes in milestone 5).
- Fuzz: the existing fuzz target with the standard packages in scope.

## Out of scope

`means` expansion, checking `native` capabilities against an engine, name resolution beyond kinds (types, fields,
states), `morph check`, the `morph parse` command and CI (milestone 6).

## Decisions for Ismail

1. **Resolver port inside one parse** (recommended) or two passes (imports first, then the file). The port keeps a
   single pass and lets the loader cache packages.
2. **Clause counts in the parser** (recommended): `once` and `optional` are part of the grammar, so the parser reports
   them; `morph check` stays for meaning.
3. **A generic `Instance` node** (as the parser plan decided), no typed nodes per standard kind. Typed views, if
   needed, come later as functions over `Instance`.

## As built (differences from the plan)

- `Resolver.Scope(imports)` takes no context: loading reads local files.
- `kinds.Scope` has `At`, `Inside(container) []*Kind` (every kind placed in the container, rather than one by name),
  `Placed(place)`, `Imported(module)` and `Declaring(name)`.
- A kind that takes the rule's clauses also takes the kinds placed among a rule's clauses; the LL(2) check covers it.
- An import outside `morph.` that is not a package is a user module: no kinds, no error.
- Not done: a kind written by its qualified name (`time.clock`) when two imported packages declare the same short
  name. No standard package or example needs it yet; it is left for when one does.
- After the core-reviewer pass: an expression slot stops before what follows it beyond its group; inside braces only
  the enclosing kind's clauses stop it; a package with errors still brings the kinds that compiled; compile errors
  reach every importer; the "not imported" hint prefers an imported package; `kinds.Declarer` is an interface.
- Goldens cover the kinds the three layer files use, not every kind of every package; the spec run covers more.
