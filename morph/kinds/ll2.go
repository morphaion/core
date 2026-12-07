package kinds

import (
	"fmt"
	"slices"
	"strings"

	"github.com/morphaion/core/morph/ast"
	"github.com/morphaion/core/morph/keyword"
	"github.com/morphaion/core/morph/token"
)

// term is what one token of input may be: a word (a keyword, which may
// be a reserved word), a token kind, or any token at all.
type term struct {
	word string
	tok  token.Kind
	any  bool
}

func (t term) String() string {
	switch {
	case t.any:
		return "…"
	case t.word != "":
		return t.word
	}
	return t.tok.String()
}

// overlaps reports whether one token can be both. A keyword is preferred
// to a name where both may stand ("no state may be called previous"), so
// a word never overlaps the Name kind; reserved words in expressions are
// words, so they do.
func (t term) overlaps(u term) bool {
	switch {
	case t.any || u.any:
		return true
	case t.word != "" || u.word != "":
		return t.word == u.word
	}
	return t.tok == u.tok
}

// seq is a prefix of at most two terms. A shorter one means the pattern
// may end there, so the next token is anything that follows it.
type seq struct {
	n int
	t [2]term
}

func (s seq) String() string {
	parts := make([]string, s.n)
	for i := range s.n {
		parts[i] = s.t[i].String()
	}
	if s.n < 2 {
		parts = append(parts, "(end)")
	}
	return strings.Join(parts, " ")
}

func one(ts ...term) []seq {
	out := make([]seq, len(ts))
	for i, t := range ts {
		out[i] = seq{n: 1, t: [2]term{t}}
	}
	return out
}

func two(a, b term) seq { return seq{n: 2, t: [2]term{a, b}} }

// conflicts reports whether two prefixes may start the same input.
func (s seq) conflicts(o seq) bool {
	if s.n == 0 || o.n == 0 {
		return true
	}
	if !s.t[0].overlaps(o.t[0]) {
		return false
	}
	return s.n < 2 || o.n < 2 || s.t[1].overlaps(o.t[1])
}

func concat(a, b []seq) []seq {
	var out []seq
	for _, x := range a {
		if x.n == 2 {
			out = appendSeq(out, x)
			continue
		}
		for _, y := range b {
			z := x
			for i := 0; i < y.n && z.n < 2; i++ {
				z.t[z.n] = y.t[i]
				z.n++
			}
			out = appendSeq(out, z)
		}
	}
	return out
}

func appendSeq(out []seq, s seq) []seq {
	if slices.Contains(out, s) {
		return out
	}
	return append(out, s)
}

func union(a, b []seq) []seq {
	out := slices.Clone(a)
	for _, s := range b {
		out = appendSeq(out, s)
	}
	return out
}

var (
	anyTerm  = term{any: true}
	nameTerm = term{tok: token.Name}
	dotTerm  = term{tok: token.Dot}
	empty    = []seq{{}}
)

func word(w keyword.Word) term { return term{word: string(w)} }

// exprStarts are the tokens an expression may start with.
var exprStarts = func() []term {
	ts := []term{nameTerm, {tok: token.Number}, {tok: token.Percent}, {tok: token.Money}, {tok: token.Duration},
		{tok: token.Version}, {tok: token.RequestID}, {tok: token.Mention}, {tok: token.String},
		{tok: token.LParen}, {tok: token.Minus}}
	for _, w := range []keyword.Word{keyword.Not, keyword.Self, keyword.None, keyword.True, keyword.False,
		keyword.Sum, keyword.Count, keyword.Min, keyword.Max, keyword.Avg, keyword.Exists} {
		ts = append(ts, word(w))
	}
	return ts
}()

// signed is a token that may follow a leading '-'.
func signed(k token.Kind) []seq {
	return append(one(term{tok: k}), two(term{tok: token.Minus}, term{tok: k}))
}

// categoryFirst is what a category starts with: a single token that may
// end it, or the first two tokens.
func categoryFirst(c Category) []seq {
	switch c {
	case Name, DeclName:
		return one(nameTerm)
	case QName:
		return append(one(nameTerm), two(nameTerm, dotTerm))
	case Path:
		self := word(keyword.Self)
		return append(one(nameTerm, self), two(nameTerm, dotTerm), two(self, dotTerm))
	case Actor:
		return append(one(nameTerm, term{tok: token.Mention}), two(nameTerm, dotTerm),
			two(term{word: "agent"}, term{tok: token.LParen}), two(term{word: "role"}, term{tok: token.LParen}))
	case Expr:
		out := make([]seq, len(exprStarts))
		for i, t := range exprStarts {
			out[i] = two(t, anyTerm)
		}
		return append(out, one(exprStarts...)...)
	case Duration:
		return one(term{tok: token.Duration})
	case Number, Integer:
		return signed(token.Number)
	case Percent:
		return signed(token.Percent)
	case Money:
		return signed(token.Money)
	case String:
		return one(term{tok: token.String})
	case Version:
		return one(term{tok: token.Version})
	case RequestID:
		return one(term{tok: token.RequestID})
	case Block:
		return []seq{two(term{tok: token.LBrace}, anyTerm), two(nameTerm, anyTerm)}
	}
	return []seq{two(anyTerm, anyTerm)}
}

// firsts computes prefixes of patterns and kinds, guarding against kinds
// that start with themselves.
type firsts struct {
	visiting map[*Kind]bool
}

func (f *firsts) pattern(items []Item) []seq {
	out := empty
	for _, it := range items {
		out = concat(out, f.item(it))
	}
	return out
}

func (f *firsts) item(it Item) []seq {
	switch it := it.(type) {
	case Keyword:
		return one(term{word: it.Word})
	case Symbol:
		return one(term{tok: it.Tok})
	case *Slot:
		single := f.slot(it)
		if !it.List {
			return single
		}
		comma := one(term{tok: token.Comma})
		return concat(single, union(empty, concat(comma, single)))
	case *Group:
		g := f.pattern(it.Items)
		switch it.Repeat {
		case ZeroOrOne:
			return union(empty, g)
		case ZeroOrMore:
			return union(empty, union(g, concat(g, g)))
		default:
			return union(g, concat(g, g))
		}
	}
	return []seq{two(anyTerm, anyTerm)}
}

func (f *firsts) slot(s *Slot) []seq {
	switch {
	case s.Words != nil:
		ts := make([]term, len(s.Words))
		for i, w := range s.Words {
			ts[i] = term{word: w}
		}
		return one(ts...)
	case s.Category != 0:
		return categoryFirst(s.Category)
	case s.Kind != nil:
		return f.instance(s.Kind)
	}
	return categoryFirst(QName) // a reference to a definition
}

// instance is what an instance of a kind starts with: its name, then a
// header; a bare kind starts with a header.
func (f *firsts) instance(k *Kind) []seq {
	if f.visiting[k] {
		return []seq{two(anyTerm, anyTerm)}
	}
	f.visiting[k] = true
	defer delete(f.visiting, k)
	var headers []seq
	for _, h := range k.Headers {
		headers = union(headers, f.pattern(h.Items))
	}
	if len(k.Headers) == 0 {
		headers = empty
	}
	if k.Bare {
		return headers
	}
	return concat(one(term{word: k.Name}), headers)
}

// alternative is one of the things that may start at a point: a header,
// a clause or a nested instance.
type alternative struct {
	what  string
	at    token.Pos
	first []seq
}

// checkLL2 reports alternatives that the first two tokens do not tell
// apart (grammar C.2): the headers of each kind; the clauses of each kind
// together with the kinds placed inside it; the kinds placed among a
// rule's clauses together with the rule's own; and the kinds placed among
// a type's members together with a field.
func (c *compiler) checkLL2(all []*Kind) {
	f := &firsts{visiting: map[*Kind]bool{}}
	for _, k := range all {
		var headers []alternative
		for i, h := range k.Headers {
			headers = append(headers, alternative{fmt.Sprintf("header %d", i+1), h.At, f.pattern(h.Items)})
		}
		c.distinct("kind "+k.Name, headers)

		var inside []alternative
		for _, cl := range k.Clauses {
			if !cl.Kernel {
				inside = append(inside, alternative{"clause " + describe(cl.Pattern), cl.At, f.pattern(cl.Pattern.Items)})
			}
		}
		if k.Base == string(keyword.Rule) {
			inside = append(inside, kernelRuleClauses(f)...)
		}
		for _, n := range all {
			if placedIn(n, k) || k.Rule && placedAt(n, ast.PlaceRule) {
				inside = append(inside, alternative{"kind " + n.FullName(), n.At, f.instance(n)})
			}
		}
		c.distinct("inside kind "+k.Name, inside)
	}

	rule := kernelRuleClauses(f)
	members := []alternative{{"a field", token.Pos{}, []seq{two(nameTerm, term{tok: token.Colon})}}}
	for _, k := range all {
		for _, p := range k.Places {
			switch p.At {
			case ast.PlaceRule:
				rule = append(rule, alternative{"kind " + k.FullName(), k.At, f.instance(k)})
			case ast.PlaceType:
				members = append(members, alternative{"kind " + k.FullName(), k.At, f.instance(k)})
			}
		}
	}
	c.distinct("among a rule's clauses", rule)
	c.distinct("among a type's members", members)
}

func kernelRuleClauses(f *firsts) []alternative {
	var out []alternative
	for _, cl := range ruleClauses(token.Pos{}) {
		out = append(out, alternative{"the rule clause " + describe(cl.Pattern), token.Pos{}, f.pattern(cl.Pattern.Items)})
	}
	return out
}

func placedAt(n *Kind, place ast.PlaceKind) bool {
	for _, p := range n.Places {
		if p.At == place {
			return true
		}
	}
	return false
}

func placedIn(n, k *Kind) bool {
	for _, p := range n.Places {
		if p.At == ast.PlaceInside && p.In == k {
			return true
		}
	}
	return false
}

// distinct reports every pair of alternatives that may start alike.
func (c *compiler) distinct(where string, alts []alternative) {
	for i, a := range alts {
		for _, b := range alts[i+1:] {
			if s, o, ok := clash(a.first, b.first); ok {
				at := a.at
				if at == (token.Pos{}) {
					at = b.at
				}
				c.errs.Add(at, "%s: %s and %s are not told apart by their first two tokens (%s / %s)",
					where, a.what, b.what, s, o)
			}
		}
	}
}

func clash(a, b []seq) (seq, seq, bool) {
	for _, s := range a {
		for _, o := range b {
			if s.conflicts(o) {
				return s, o, true
			}
		}
	}
	return seq{}, seq{}, false
}

// describe names a pattern by its leading keywords.
func describe(p Pattern) string {
	var words []string
	for _, it := range p.Items {
		kw, ok := it.(Keyword)
		if !ok {
			break
		}
		words = append(words, kw.Word)
	}
	if len(words) == 0 {
		if s, ok := p.Items[0].(*Slot); ok {
			return s.Label + ":"
		}
		return "…"
	}
	return "'" + strings.Join(words, " ") + "'"
}
