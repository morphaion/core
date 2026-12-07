package kinds

import (
	"iter"
	"maps"
	"slices"
	"strings"

	"github.com/morphaion/core/morph/ast"
	"github.com/morphaion/core/morph/diag"
	"github.com/morphaion/core/morph/keyword"
	"github.com/morphaion/core/morph/lexer"
	"github.com/morphaion/core/morph/token"
)

// Set is the kinds of a group of packages, compiled and checked.
type Set interface {
	// Lookup finds a kind by its full name, or by its own name when only
	// one package declares that name.
	Lookup(name string) (*Kind, bool)
	// All yields every kind, by full name.
	All() iter.Seq[*Kind]
	// At reports whether a kind of that name may be written at a place
	// of the kernel.
	At(place ast.PlaceKind, name string) bool
	// Named yields the kinds of that own name, one per package.
	Named(name string) []*Kind
}

type set struct {
	byFull  map[string]*Kind
	byShort map[string][]*Kind
}

var _ Set = (*set)(nil)

// Compile compiles the kind declarations of package files and checks
// them. It returns the kinds that compiled, and every error found.
//
// Names are resolved over all the files given: a kind's own package
// first, then any package. Scoping them by the package's imports follows
// with import resolution.
func Compile(files ...*ast.File) (Set, error) {
	c := &compiler{
		set:  &set{byFull: map[string]*Kind{}, byShort: map[string][]*Kind{}},
		defs: map[*Kind]*ast.KindDef{},
	}
	for _, f := range files {
		c.collect(f)
	}
	kinds := slices.SortedFunc(maps.Keys(c.defs), func(a, b *Kind) int { return strings.Compare(a.FullName(), b.FullName()) })
	for _, k := range kinds {
		c.resolve(k, c.defs[k])
	}
	for _, k := range kinds {
		c.inherit(k, map[*Kind]bool{})
	}
	for _, k := range kinds {
		c.validate(k)
	}
	c.checkLL2(kinds)
	setFirsts(kinds)
	return c.set, c.errs.Err()
}

type compiler struct {
	set       *set
	defs      map[*Kind]*ast.KindDef
	inherited map[*Kind]bool
	errs      diag.List
}

// collect registers the kinds of one file, unresolved.
func (c *compiler) collect(f *ast.File) {
	module := ""
	if f.Module != nil {
		module = f.Module.Name.String()
	}
	for _, d := range f.Defs {
		kd, ok := d.(*ast.KindDef)
		if !ok {
			continue
		}
		k := &Kind{At: kd.At, Module: module, Name: kd.Name.Name.Name, Internal: kd.Internal}
		if kd.Doc != nil {
			k.Doc = kd.Doc.Value
		}
		if prev, dup := c.set.byFull[k.FullName()]; dup {
			c.errs.Add(k.At, "kind %s is declared twice; the first is at %s", k.FullName(), prev.At)
			continue
		}
		c.set.byFull[k.FullName()] = k
		c.set.byShort[k.Name] = append(c.set.byShort[k.Name], k)
		c.defs[k] = kd
	}
}

// find resolves a kind name written in the package of from.
func (c *compiler) find(from *Kind, name string) (k *Kind, ambiguous bool) {
	if strings.Contains(name, ".") {
		return c.set.byFull[name], false
	}
	if k, ok := c.set.byFull[from.Module+"."+name]; ok {
		return k, false
	}
	switch ks := c.set.byShort[name]; len(ks) {
	case 0:
		return nil, false
	case 1:
		return ks[0], false
	default:
		return nil, true
	}
}

// resolve fills a kind from its declaration.
func (c *compiler) resolve(k *Kind, d *ast.KindDef) {
	for _, p := range d.Places {
		pl := Place{At: p.Kind}
		if p.Kind == ast.PlaceInside {
			pl.In = c.kindRef(k, p.In.String(), p.At)
			if pl.In == nil {
				continue
			}
		}
		k.Places = append(k.Places, pl)
	}
	if d.Base != nil {
		k.Base = d.Base.String()
		if k.Base != string(keyword.Rule) {
			if b := c.kindRef(k, k.Base, d.Base.Pos()); b != nil {
				k.Base = b.FullName()
			} else {
				k.Base = ""
			}
		}
	}
	for _, it := range d.Items {
		c.kindItem(k, it)
	}
}

// kindItem adds one item of a declaration to the kind.
func (c *compiler) kindItem(k *Kind, it ast.KindItem) {
	switch it.Kind {
	case ast.ItemHeader:
		k.Headers = append(k.Headers, c.pattern(k, it))
	case ast.ItemOnce, ast.ItemOptional, ast.ItemMany:
		k.Clauses = append(k.Clauses, Clause{At: it.At, Count: counts[it.Kind], Pattern: c.pattern(k, it)})
	case ast.ItemBodyInline:
		k.Inline = true
	case ast.ItemBare:
		k.Bare = true
	case ast.ItemNative, ast.ItemMeans:
		if k.Native != "" || k.Means != nil {
			c.errs.Add(it.At, "kind %s has more than one meaning; give either 'native' or 'means'", k.Name)
		}
		if it.Kind == ast.ItemMeans {
			k.Means = append([]ast.Def{}, it.Means...)
			return
		}
		k.Native = it.Native.String()
		if it.Version != nil {
			k.Version = it.Version.Text
		}
	}
}

var counts = map[ast.KindItemKind]Count{ast.ItemOnce: Once, ast.ItemOptional: Optional, ast.ItemMany: Many}

func (c *compiler) kindRef(from *Kind, name string, at token.Pos) *Kind {
	r, ambiguous := c.find(from, name)
	switch {
	case ambiguous:
		c.errs.Add(at, "kind %q is declared by more than one package; write it in full", name)
	case r == nil:
		c.errs.Add(at, "unknown kind %q", name)
	}
	return r
}

func (c *compiler) pattern(k *Kind, it ast.KindItem) Pattern {
	return Pattern{At: it.At, Items: c.items(k, it.Pattern)}
}

func (c *compiler) items(k *Kind, in []ast.PatternItem) []Item {
	out := make([]Item, 0, len(in))
	for _, p := range in {
		switch p := p.(type) {
		case *ast.Keyword:
			out = append(out, Keyword{Word: p.Word.Name})
		case *ast.Symbol:
			out = append(out, Symbol{Text: p.Text.Value, Tok: symbolToken(p.Text.Value)})
		case *ast.Slot:
			out = append(out, c.slot(k, p))
		case *ast.Group:
			out = append(out, &Group{Items: c.items(k, p.Items), Repeat: repeats[p.Repeat]})
		}
	}
	return out
}

var repeats = map[token.Kind]Repeat{token.Question: ZeroOrOne, token.Star: ZeroOrMore, token.Plus: OneOrMore}

// symbolToken is the token a literal symbol of a pattern lexes to.
func symbolToken(text string) token.Kind {
	return lexer.New("", []byte(text)).Next().Kind
}

func (c *compiler) slot(k *Kind, s *ast.Slot) *Slot {
	out := &Slot{At: s.Label.At, Label: s.Label.Name, List: s.List}
	if len(s.Types) > 1 {
		for _, t := range s.Types {
			out.Words = append(out.Words, t.String())
		}
		return out
	}
	name := s.Types[0].String()
	if cat, ok := categories[name]; ok {
		out.Category = cat
		return out
	}
	r, ambiguous := c.find(k, name)
	switch {
	case ambiguous:
		c.errs.Add(s.Types[0].Pos(), "kind %q is declared by more than one package; write it in full", name)
	case r != nil:
		out.Kind = r
	default:
		out.Type = name
	}
	return out
}

// inherit appends the clauses of a kind's base, once.
func (c *compiler) inherit(k *Kind, visiting map[*Kind]bool) {
	if c.inherited == nil {
		c.inherited = map[*Kind]bool{}
	}
	if c.inherited[k] || k.Base == "" {
		return
	}
	if visiting[k] {
		c.errs.Add(k.At, "kind %s takes its own clauses through its base", k.Name)
		return
	}
	visiting[k] = true
	if k.Base == string(keyword.Rule) {
		k.Clauses = append(k.Clauses, ruleClauses(k.At)...)
		k.Rule = true
	} else if b := c.set.byFull[k.Base]; b != nil {
		c.inherit(b, visiting)
		k.Clauses = append(k.Clauses, b.Clauses...)
		k.Rule = b.Rule
	}
	c.inherited[k] = true
}

// ruleClauses are the clauses of the kernel's rule (grammar A).
func ruleClauses(at token.Pos) []Clause {
	clause := func(n Count, word string, cat Category, label string) Clause {
		return Clause{At: at, Count: n, Kernel: true, Pattern: Pattern{At: at, Items: []Item{
			Keyword{Word: word}, &Slot{At: at, Label: label, Category: cat},
		}}}
	}
	return []Clause{
		clause(Many, string(keyword.When), Expr, "condition"),
		clause(Many, string(keyword.Require), Expr, "condition"),
		clause(Optional, string(keyword.Because), String, "reason"),
	}
}

// validate checks what a kind declaration must say (grammar C.1).
func (c *compiler) validate(k *Kind) {
	if n := keyword.Word(k.Name); n == keyword.Kind || n == keyword.Internal {
		c.errs.Add(k.At, "no kind may be named %q", k.Name)
	}
	if k.Native == "" && k.Means == nil {
		c.errs.Add(k.At, "kind %s has no meaning; give 'native' or 'means'", k.Name)
	}
	if k.Bare {
		if len(k.Places) > 0 {
			c.errs.Add(k.At, "bare kind %s has no place of its own; it is used as the type of a slot", k.Name)
		}
		if len(k.Headers) == 0 {
			c.errs.Add(k.At, "bare kind %s needs a header: its instances start with it", k.Name)
		}
	}
	if !k.Bare && len(k.Places) == 0 {
		k.Places = []Place{{At: ast.PlaceModule}}
	}
}

func (s *set) Lookup(name string) (*Kind, bool) {
	if k, ok := s.byFull[name]; ok {
		return k, true
	}
	if ks := s.byShort[name]; len(ks) == 1 {
		return ks[0], true
	}
	return nil, false
}

func (s *set) All() iter.Seq[*Kind] {
	return func(yield func(*Kind) bool) {
		for _, name := range slices.Sorted(maps.Keys(s.byFull)) {
			if !yield(s.byFull[name]) {
				return
			}
		}
	}
}

func (s *set) At(place ast.PlaceKind, name string) bool {
	for _, k := range s.byShort[name] {
		for _, p := range k.Places {
			if p.At == place {
				return true
			}
		}
	}
	return false
}

func (s *set) Named(name string) []*Kind { return s.byShort[name] }
