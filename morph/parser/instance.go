package parser

import (
	"fmt"
	"strings"

	"github.com/morphaion/core/morph/ast"
	"github.com/morphaion/core/morph/kinds"
	"github.com/morphaion/core/morph/token"
)

// kindAt is the kind that the current token names at a place of the
// kernel, or nil.
func (r *reader) kindAt(place ast.PlaceKind) *kinds.Kind {
	if !r.is(token.Name) {
		return nil
	}
	return r.scope.At(place, r.cur().Text)
}

// unknown fails at a name that no kind in scope may stand for at this
// point. When a package declares a kind of that name, the message says
// which one: not imported, or imported but not placed here.
func (r *reader) unknown(t token.Token, where, otherwise string) {
	if module, layer, ok := r.scope.Declaring(t.Text); ok {
		if !r.scope.Imported(module) {
			r.fail("'%s' is not imported. It is declared by %s (layer %d).", t.Text, module, layer)
		}
		r.fail("kind %s.%s cannot stand %s", module, t.Text, where)
	}
	r.fail("%s", otherwise)
}

// alternative is one thing that may start inside an instance: a clause
// of its kind, or an instance of a kind placed inside it.
type alternative struct {
	clause int // index into the kind's clauses, or -1
	kind   *kinds.Kind
	first  kinds.First
}

func (r *reader) alternatives(k *kinds.Kind) []alternative {
	var alts []alternative
	for i, c := range k.Clauses {
		alts = append(alts, alternative{clause: i, first: c.Pattern.First})
	}
	for _, n := range r.scope.Inside(k) {
		alts = append(alts, alternative{clause: -1, kind: n, first: n.First})
	}
	if k.Rule {
		// A kind that takes the rule's clauses also takes the kinds
		// placed among a rule's clauses.
		for _, n := range r.scope.Placed(ast.PlaceRule) {
			alts = append(alts, alternative{clause: -1, kind: n, first: n.First})
		}
	}
	return alts
}

// instance parses an instance of k (grammar C.2): its name unless the
// kind is bare, a header, then a body of clauses and nested instances,
// in braces or, with 'body inline', directly after the header.
func (r *reader) instance(k *kinds.Kind) *ast.Instance {
	in := &ast.Instance{At: r.cur().Pos, Full: k.FullName()}
	if !k.Bare {
		t := r.cur()
		if !kinds.IsWord(t, k.Name) {
			r.fail("expected %s, found %s", k.Name, t)
		}
		r.next()
		in.Kind = ast.QName{Parts: []ast.Ident{{At: t.Pos, Name: t.Text}}}
	}
	alts := r.alternatives(k)
	depth := len(r.stops)
	for _, a := range alts {
		r.stops = append(r.stops, a.first)
	}
	defer func() { r.stops = r.stops[:depth] }()

	r.header(k, in)
	r.body(k, in, alts)
	return in
}

// header matches the one header whose first two tokens are the input's;
// the LL(2) check of the package guarantees there is at most one.
func (r *reader) header(k *kinds.Kind, in *ast.Instance) {
	if len(k.Headers) == 0 {
		return
	}
	pick := -1
	for i, h := range k.Headers {
		if h.First.Match(r.cur(), r.peek()) {
			pick = i
			break
		}
	}
	if pick < 0 {
		for i, h := range k.Headers {
			if h.First.Empty() {
				pick = i
				break
			}
		}
	}
	if pick < 0 {
		r.fail("%s does not start any header of kind %s", r.cur(), k.Name)
	}
	in.Header = pick + 1
	r.items(k, k.Headers[pick].Items, &in.Slots, nil)
}

// body parses the clauses and nested instances, then checks how often
// each clause appeared.
func (r *reader) body(k *kinds.Kind, in *ast.Instance, alts []alternative) {
	if len(alts) == 0 {
		return
	}
	counts := make([]int, len(k.Clauses))
	switch {
	case k.Inline:
		for r.bodyItem(k, in, alts, counts) {
		}
	case r.is(token.LBrace):
		r.next()
		// Inside the braces only this kind's clauses and nested kinds can
		// follow an expression; the ancestors' cannot start before '}'.
		saved := r.stops
		r.stops = nil
		for _, a := range alts {
			r.stops = append(r.stops, a.first)
		}
		defer func() { r.stops = saved }()
		for !r.is(token.RBrace) && !r.is(token.EOF) {
			if !r.bodyItem(k, in, alts, counts) {
				t := r.cur()
				msg := fmt.Sprintf("expected a clause of %s or a kind placed inside it, found %s", k.Name, t)
				if t.Kind == token.Name {
					r.unknown(t, "inside "+k.Name, msg)
				}
				r.fail("%s", msg)
			}
		}
		r.expect(token.RBrace)
	}
	for i, c := range k.Clauses {
		if c.Count == kinds.Once && counts[i] == 0 {
			r.report(in.At, fmt.Sprintf("%s needs the clause %s", k.Name, c.Pattern.Name()))
		}
	}
}

func (r *reader) bodyItem(k *kinds.Kind, in *ast.Instance, alts []alternative, counts []int) bool {
	for _, a := range alts {
		if !a.first.Match(r.cur(), r.peek()) {
			continue
		}
		if a.kind != nil {
			in.Nested = append(in.Nested, r.instance(a.kind))
			return true
		}
		c := k.Clauses[a.clause]
		cv := &ast.ClauseValue{At: r.cur().Pos, Clause: c.Pattern.Name()}
		counts[a.clause]++
		if counts[a.clause] == 2 && c.Count != kinds.Many {
			r.report(cv.At, fmt.Sprintf("the clause %s of %s may appear only once", c.Pattern.Name(), k.Name))
		}
		r.items(k, c.Pattern.Items, &cv.Slots, nil)
		in.Clauses = append(in.Clauses, cv)
		return true
	}
	return false
}

// items matches pattern items in order, collecting slot values. follow
// is what may come after these items inside the pattern (the rest of the
// enclosing groups and items), so an expression slot stops before it.
func (r *reader) items(owner *kinds.Kind, items []kinds.Item, out *[]ast.SlotValue, follow []kinds.First) {
	for i, it := range items {
		switch it := it.(type) {
		case kinds.Keyword:
			if !kinds.IsWord(r.cur(), it.Word) {
				r.fail("expected %q, found %s", it.Word, r.cur())
			}
			r.next()
		case kinds.Symbol:
			if !r.is(it.Tok) {
				r.fail("expected %q, found %s", it.Text, r.cur())
			}
			r.next()
		case *kinds.Slot:
			depth := len(r.stops)
			if rest := items[i+1:]; len(rest) > 0 {
				r.stops = append(r.stops, kinds.FirstOf(rest))
			}
			r.stops = append(r.stops, follow...)
			values := r.slot(owner, it)
			r.stops = r.stops[:depth]
			addValues(out, it.Label, values)
		case *kinds.Group:
			inner := append([]kinds.First{}, follow...)
			if rest := items[i+1:]; len(rest) > 0 {
				inner = append(inner, kinds.FirstOf(rest))
			}
			if it.Repeat != kinds.ZeroOrOne {
				inner = append(inner, it.First)
			}
			r.group(owner, it, out, inner)
		}
	}
}

func addValues(out *[]ast.SlotValue, label string, values []ast.Node) {
	for i := range *out {
		if (*out)[i].Label == label {
			(*out)[i].Values = append((*out)[i].Values, values...)
			return
		}
	}
	*out = append(*out, ast.SlotValue{Label: label, Values: values})
}

// group matches a group while its first two tokens are the input's.
func (r *reader) group(owner *kinds.Kind, g *kinds.Group, out *[]ast.SlotValue, follow []kinds.First) {
	if g.Repeat == kinds.OneOrMore {
		r.items(owner, g.Items, out, follow)
	}
	for g.First.Match(r.cur(), r.peek()) {
		at := r.cur().Pos.Offset
		r.items(owner, g.Items, out, follow)
		if g.Repeat == kinds.ZeroOrOne || r.cur().Pos.Offset == at {
			return
		}
	}
}

// slot parses one slot's value, or its values when it is a list.
func (r *reader) slot(owner *kinds.Kind, s *kinds.Slot) []ast.Node {
	values := r.slotValue(owner, s)
	for s.List && r.is(token.Comma) {
		r.next()
		values = append(values, r.slotValue(owner, s)...)
	}
	return values
}

func (r *reader) slotValue(owner *kinds.Kind, s *kinds.Slot) []ast.Node {
	switch {
	case s.Words != nil:
		t := r.cur()
		for _, w := range s.Words {
			if kinds.IsWord(t, w) {
				r.next()
				return []ast.Node{&ast.Ident{At: t.Pos, Name: t.Text}}
			}
		}
		r.fail("expected %s, found %s", strings.Join(s.Words, " or "), t)
	case s.Kind != nil:
		return []ast.Node{r.instance(s.Kind)}
	case s.Type != "":
		return []ast.Node{r.qname()}
	}
	switch s.Category {
	case kinds.Name:
		id := r.ident()
		return []ast.Node{&id}
	case kinds.DeclName:
		d := r.declName()
		return []ast.Node{&d}
	case kinds.QName:
		return []ast.Node{r.qname()}
	case kinds.Path:
		return []ast.Node{r.path()}
	case kinds.Expr:
		return []ast.Node{r.expr()}
	case kinds.Actor:
		return []ast.Node{r.actor()}
	case kinds.Duration:
		return []ast.Node{r.literal(token.Duration)}
	case kinds.Number:
		return []ast.Node{r.signed(token.Number)}
	case kinds.Integer:
		if r.is(token.Number) && strings.ContainsAny(r.cur().Text, ".") {
			r.fail("expected a whole number, found %s", r.cur())
		}
		return []ast.Node{r.signed(token.Number)}
	case kinds.Percent:
		return []ast.Node{r.signed(token.Percent)}
	case kinds.Money:
		return []ast.Node{r.signed(token.Money)}
	case kinds.String:
		return []ast.Node{r.literal(token.String)}
	case kinds.Version:
		return []ast.Node{r.literal(token.Version)}
	case kinds.RequestID:
		return []ast.Node{r.literal(token.RequestID)}
	case kinds.Block:
		return r.block(owner)
	}
	r.fail("slot %s has no category", s.Label)
	return nil
}

func (r *reader) literal(k token.Kind) *ast.Literal {
	return &ast.Literal{Tok: r.expect(k)}
}

// signed parses a literal with an optional leading '-'.
func (r *reader) signed(k token.Kind) ast.Expr {
	if r.is(token.Minus) && r.peek().Kind == k {
		t := r.next()
		return &ast.Neg{At: t.Pos, X: r.literal(k)}
	}
	return r.literal(k)
}

// block parses a Block slot: one instance, or several in braces, of the
// kinds placed inside the owner.
func (r *reader) block(owner *kinds.Kind) []ast.Node {
	candidates := r.scope.Inside(owner)
	pick := func() *kinds.Kind {
		for _, k := range candidates {
			if k.First.Match(r.cur(), r.peek()) {
				return k
			}
		}
		return nil
	}
	if !r.is(token.LBrace) {
		k := pick()
		if k == nil {
			r.fail("expected a kind placed inside %s, found %s", owner.Name, r.cur())
		}
		return []ast.Node{r.instance(k)}
	}
	r.next()
	saved := r.stops
	r.stops = nil // each instance in the block brings its own stops
	defer func() { r.stops = saved }()
	var out []ast.Node
	for !r.is(token.RBrace) && !r.is(token.EOF) {
		k := pick()
		if k == nil {
			r.fail("expected a kind placed inside %s, found %s", owner.Name, r.cur())
		}
		out = append(out, r.instance(k))
	}
	r.expect(token.RBrace)
	return out
}

// stopped reports whether the expression being read must end before the
// current token, because a clause or an item that may follow starts here.
func (r *reader) stopped() bool {
	for _, f := range r.stops {
		if f.Keyed(r.cur(), r.peek()) {
			return true
		}
	}
	return false
}

// nested parses a parenthesized part of an expression: inside it, no
// clause can start, so no stop applies.
func (r *reader) nested(parse func()) {
	saved := r.stops
	r.stops = nil
	defer func() { r.stops = saved }()
	parse()
}
