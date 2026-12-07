package kinds

import (
	"github.com/morphaion/core/morph/token"
)

// First is what an alternative may start with: prefixes of at most two
// tokens, the same sets the LL(2) check compares. The parser matches the
// current token and the next one against it to choose a header, a clause
// or a nested instance.
type First []seq

// Match reports whether the alternative may start with tokens a and b.
// An alternative that may be empty does not match by that alone: see
// Empty.
func (f First) Match(a, b token.Token) bool {
	for _, s := range f {
		if s.n > 0 && s.t[0].matches(a) && (s.n == 1 || s.t[1].matches(b)) {
			return true
		}
	}
	return false
}

// Keyed reports whether the alternative starts with a keyword and may
// start with tokens a and b. An expression stops before such a token
// pair: a clause keyword that the expression grammar also uses (within,
// for, in) belongs to the clause.
func (f First) Keyed(a, b token.Token) bool {
	for _, s := range f {
		if s.n > 0 && s.t[0].word != "" && s.t[0].matches(a) && (s.n == 1 || s.t[1].matches(b)) {
			return true
		}
	}
	return false
}

// FirstOf is what a sequence of pattern items starts with: the parser
// asks it for the items that follow a slot, to know where the slot's
// expression ends.
func FirstOf(items []Item) First {
	f := &firsts{visiting: map[*Kind]bool{}}
	return First(f.pattern(items))
}

// Empty reports whether the alternative may match no tokens at all.
func (f First) Empty() bool {
	for _, s := range f {
		if s.n == 0 {
			return true
		}
	}
	return false
}

// matches reports whether a token is the term.
func (t term) matches(tok token.Token) bool {
	switch {
	case t.any:
		return true
	case t.word != "":
		return (tok.Kind == token.Name || tok.Kind == token.Reserved) && tok.Text == t.word
	}
	return tok.Kind == t.tok
}

// setFirsts stores the first sets of every kind, pattern and group, for
// the parser. It runs after the LL(2) check, on the same computation.
func setFirsts(all []*Kind) {
	f := &firsts{visiting: map[*Kind]bool{}}
	for _, k := range all {
		k.First = First(f.instance(k))
		for i := range k.Headers {
			setPattern(f, &k.Headers[i])
		}
		for i := range k.Clauses {
			setPattern(f, &k.Clauses[i].Pattern)
		}
	}
}

func setPattern(f *firsts, p *Pattern) {
	p.First = First(f.pattern(p.Items))
	setGroups(f, p.Items)
}

func setGroups(f *firsts, items []Item) {
	for _, it := range items {
		if g, ok := it.(*Group); ok {
			g.First = First(f.pattern(g.Items))
			setGroups(f, g.Items)
		}
	}
}

// Name names a pattern by its leading keywords, as error messages do:
// 'requires', or the first slot's label.
func (p Pattern) Name() string { return describe(p) }

// IsWord reports whether a token can stand for the keyword w: a name or a
// reserved word with that text.
func IsWord(t token.Token, w string) bool {
	return (t.Kind == token.Name || t.Kind == token.Reserved) && t.Text == w
}
