package parser

import (
	"github.com/morphaion/core/morph/ast"
	"github.com/morphaion/core/morph/token"
)

// expr parses Expr ::= AndExpr ('or' AndExpr)*.
func (r *reader) expr() ast.Expr {
	x := r.andExpr()
	for r.word("or") {
		r.next()
		x = &ast.Binary{Op: "or", X: x, Y: r.andExpr()}
	}
	return x
}

func (r *reader) andExpr() ast.Expr {
	x := r.notExpr()
	for r.word("and") {
		r.next()
		x = &ast.Binary{Op: "and", X: x, Y: r.notExpr()}
	}
	return x
}

func (r *reader) notExpr() ast.Expr {
	if r.word("not") {
		t := r.next()
		return &ast.Not{At: t.Pos, X: r.notExpr()}
	}
	return r.comparison()
}

var compareOps = map[token.Kind]string{
	token.Eq: "=", token.NotEq: "!=", token.Lt: "<", token.LtEq: "<=", token.Gt: ">", token.GtEq: ">=",
}

// comparison parses Sum (CompareOp Sum | 'not'? 'in' Path)? Temporal?.
func (r *reader) comparison() ast.Expr {
	x := r.sum()
	switch {
	case compareOps[r.cur().Kind] != "":
		op := compareOps[r.next().Kind]
		x = &ast.Compare{Op: op, X: x, Y: r.sum()}
	case r.word("in"):
		r.next()
		x = &ast.In{X: x, Set: r.path()}
	case r.word("not") && isWord(r.peek(), "in"):
		r.next()
		r.next()
		x = &ast.In{X: x, Not: true, Set: r.path()}
	}
	return r.temporal(x)
}

// temporal parses Temporal ::= 'within' (Duration | Path) (('in'|'on') QName)? 'of' Path
// | 'for' Duration. LL(2): 'for' followed by a duration is temporal;
// followed by a name it is an aggregate's generator.
func (r *reader) temporal(x ast.Expr) ast.Expr {
	switch {
	case r.word("within") && (r.peek().Kind == token.Duration || r.peek().Kind == token.Name):
		r.next()
		t := &ast.Temporal{X: x, Op: "within"}
		if r.is(token.Duration) {
			t.Limit = &ast.Literal{Tok: r.next()}
		} else {
			t.Limit = r.path()
		}
		if r.word("in") || r.word("on") {
			t.Clock = r.next().Text
			q := r.qname()
			t.Calendar = &q
		}
		r.expectWord("of")
		t.Of = r.path()
		return t
	case r.word("for") && r.peek().Kind == token.Duration:
		r.next()
		return &ast.Temporal{X: x, Op: "for", Limit: &ast.Literal{Tok: r.next()}}
	}
	return x
}

func (r *reader) sum() ast.Expr {
	x := r.product()
	for r.is(token.Plus) || r.is(token.Minus) {
		op := r.next().Text
		x = &ast.Binary{Op: op, X: x, Y: r.product()}
	}
	return x
}

func (r *reader) product() ast.Expr {
	x := r.unary()
	for r.is(token.Star) || r.is(token.Slash) {
		op := r.next().Text
		x = &ast.Binary{Op: op, X: x, Y: r.unary()}
	}
	return x
}

func (r *reader) unary() ast.Expr {
	if r.is(token.Minus) {
		t := r.next()
		return &ast.Neg{At: t.Pos, X: r.unary()}
	}
	return r.primary()
}

var aggregates = map[string]bool{"sum": true, "count": true, "min": true, "max": true, "avg": true}

// primary parses Literal | Aggregate | PercentOf | Call | Path | '(' Expr ')'.
func (r *reader) primary() ast.Expr {
	t := r.cur()
	switch {
	case t.Kind == token.Reserved && aggregates[t.Text]:
		return r.aggregate()
	case t.Kind == token.Percent && isWord(r.peek(), "of"):
		r.next()
		r.next()
		return &ast.PercentOf{Percent: t, X: r.primary()}
	case isLiteral(t):
		r.next()
		return &ast.Literal{Tok: t}
	case t.Kind == token.Name || isWord(t, "self"):
		p := r.path()
		if r.is(token.LParen) {
			return r.call(p)
		}
		return p
	case t.Kind == token.LParen:
		r.next()
		x := r.expr()
		r.expect(token.RParen)
		return &ast.Paren{At: t.Pos, X: x}
	}
	r.fail("expected an expression, found %s", t)
	return nil
}

func isLiteral(t token.Token) bool {
	switch t.Kind {
	case token.Number, token.Percent, token.Money, token.Duration, token.String,
		token.Version, token.Mention, token.RequestID:
		return true
	}
	return isWord(t, "none") || isWord(t, "true") || isWord(t, "false")
}

// path parses Path ::= (Name | 'self') ('.' Name)*.
func (r *reader) path() *ast.Path {
	t := r.cur()
	if t.Kind != token.Name && !isWord(t, "self") {
		r.fail("expected a path, found %s", t)
	}
	r.next()
	p := &ast.Path{Parts: []ast.Ident{{At: t.Pos, Name: t.Text}}}
	for r.is(token.Dot) && r.peek().Kind == token.Name {
		r.next()
		p.Parts = append(p.Parts, r.ident())
	}
	return p
}

// call parses Path '(' (Arg (',' Arg)*)? ')', Arg ::= Expr | 'distinct' 'from' Path.
func (r *reader) call(fn *ast.Path) *ast.Call {
	c := &ast.Call{Fn: fn}
	r.expect(token.LParen)
	if !r.is(token.RParen) {
		c.Args = append(c.Args, r.arg())
		for r.accept(token.Comma) {
			c.Args = append(c.Args, r.arg())
		}
	}
	r.expect(token.RParen)
	return c
}

func (r *reader) arg() ast.Expr {
	if r.word("distinct") && isWord(r.peek(), "from") {
		t := r.next()
		r.next()
		return &ast.Distinct{At: t.Pos, From: r.path()}
	}
	return r.expr()
}

// aggregate parses fn '(' Expr 'for' Name 'in' Path ('where' Expr)? ('over' 'last' Duration)? ')'.
func (r *reader) aggregate() *ast.Aggregate {
	t := r.next()
	a := &ast.Aggregate{At: t.Pos, Fn: t.Text}
	r.expect(token.LParen)
	a.Value = r.expr()
	r.expectWord("for")
	a.Var = r.ident()
	r.expectWord("in")
	a.In = r.path()
	if r.acceptWord("where") {
		a.Where = r.expr()
	}
	if r.acceptWord("over") {
		r.expectWord("last")
		d := r.expect(token.Duration)
		a.Over = &d
	}
	r.expect(token.RParen)
	return a
}
