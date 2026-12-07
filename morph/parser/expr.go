package parser

import (
	"github.com/morphaion/core/morph/ast"
	"github.com/morphaion/core/morph/keyword"
	"github.com/morphaion/core/morph/token"
)

// expr parses Expr ::= AndExpr ('or' AndExpr)*.
func (r *reader) expr() ast.Expr {
	x := r.andExpr()
	for r.word(keyword.Or) && !r.stopped() {
		r.next()
		x = &ast.Binary{Op: ast.OpOr, X: x, Y: r.andExpr()}
	}
	return x
}

func (r *reader) andExpr() ast.Expr {
	x := r.notExpr()
	for r.word(keyword.And) && !r.stopped() {
		r.next()
		x = &ast.Binary{Op: ast.OpAnd, X: x, Y: r.notExpr()}
	}
	return x
}

func (r *reader) notExpr() ast.Expr {
	if r.word(keyword.Not) {
		t := r.next()
		return &ast.Not{At: t.Pos, X: r.notExpr()}
	}
	return r.comparison()
}

var compareOps = map[token.Kind]ast.Op{
	token.Eq: ast.OpEq, token.NotEq: ast.OpNotEq, token.Lt: ast.OpLt, token.LtEq: ast.OpLtEq, token.Gt: ast.OpGt, token.GtEq: ast.OpGtEq,
}

var arithOps = map[token.Kind]ast.Op{
	token.Plus: ast.OpAdd, token.Minus: ast.OpSub, token.Star: ast.OpMul, token.Slash: ast.OpDiv,
}

// comparison parses Sum (CompareOp Sum | 'not'? 'in' Path)? Temporal?.
func (r *reader) comparison() ast.Expr {
	x := r.sum()
	switch {
	case compareOps[r.cur().Kind] != 0:
		op := compareOps[r.next().Kind]
		x = &ast.Compare{Op: op, X: x, Y: r.sum()}
	case r.word(keyword.In) && !r.stopped():
		r.next()
		x = &ast.In{X: x, Set: r.path()}
	case r.word(keyword.Not) && isWord(r.peek(), keyword.In) && !r.stopped():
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
	case r.word(keyword.Within) && (r.peek().Kind == token.Duration || r.peek().Kind == token.Name) && !r.stopped():
		r.next()
		t := &ast.Temporal{X: x, Op: ast.OpWithin}
		if r.is(token.Duration) {
			t.Limit = &ast.Literal{Tok: r.next()}
		} else {
			t.Limit = r.path()
		}
		if r.word(keyword.In) || r.word(keyword.On) {
			t.Clock = keyword.Word(r.next().Text)
			q := r.qname()
			t.Calendar = &q
		}
		r.expectWord(keyword.Of)
		t.Of = r.path()
		return t
	case r.word(keyword.For) && r.peek().Kind == token.Duration && !r.stopped():
		r.next()
		return &ast.Temporal{X: x, Op: ast.OpFor, Limit: &ast.Literal{Tok: r.next()}}
	}
	return x
}

func (r *reader) sum() ast.Expr {
	x := r.product()
	for r.is(token.Plus) || r.is(token.Minus) {
		op := arithOps[r.next().Kind]
		x = &ast.Binary{Op: op, X: x, Y: r.product()}
	}
	return x
}

func (r *reader) product() ast.Expr {
	x := r.unary()
	for r.is(token.Star) || r.is(token.Slash) {
		op := arithOps[r.next().Kind]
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

// primary parses Literal | Aggregate | PercentOf | Call | Path | '(' Expr ')'.
func (r *reader) primary() ast.Expr {
	t := r.cur()
	switch {
	case t.Kind == token.Reserved && keyword.IsAggregate(t.Text):
		return r.aggregate()
	case t.Kind == token.Percent && isWord(r.peek(), keyword.Of):
		r.next()
		r.next()
		return &ast.PercentOf{Percent: t, X: r.primary()}
	case isLiteral(t):
		r.next()
		return &ast.Literal{Tok: t}
	case t.Kind == token.Name || isWord(t, keyword.Self):
		p := r.path()
		if r.is(token.LParen) {
			return r.call(p)
		}
		return p
	case t.Kind == token.LParen:
		r.next()
		var x ast.Expr
		r.nested(func() { x = r.expr() })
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
	return isWord(t, keyword.None) || isWord(t, keyword.True) || isWord(t, keyword.False)
}

// path parses Path ::= (Name | 'self') ('.' Name)*.
func (r *reader) path() *ast.Path {
	t := r.cur()
	if t.Kind != token.Name && !isWord(t, keyword.Self) {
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
	r.nested(func() {
		if !r.is(token.RParen) {
			c.Args = append(c.Args, r.arg())
			for r.accept(token.Comma) {
				c.Args = append(c.Args, r.arg())
			}
		}
	})
	r.expect(token.RParen)
	return c
}

func (r *reader) arg() ast.Expr {
	if r.word(keyword.Distinct) && isWord(r.peek(), keyword.From) {
		t := r.next()
		r.next()
		return &ast.Distinct{At: t.Pos, From: r.path()}
	}
	return r.expr()
}

// aggregate parses fn '(' Expr 'for' Name 'in' Path ('where' Expr)? ('over' 'last' Duration)? ')'.
func (r *reader) aggregate() *ast.Aggregate {
	t := r.next()
	a := &ast.Aggregate{At: t.Pos, Fn: keyword.Word(t.Text)}
	r.expect(token.LParen)
	saved := r.stops
	r.stops = nil
	defer func() { r.stops = saved }()
	a.Value = r.expr()
	r.expectWord(keyword.For)
	a.Var = r.ident()
	r.expectWord(keyword.In)
	a.In = r.path()
	if r.acceptWord(keyword.Where) {
		a.Where = r.expr()
	}
	if r.acceptWord(keyword.Over) {
		r.expectWord(keyword.Last)
		d := r.expect(token.Duration)
		a.Over = &d
	}
	r.expect(token.RParen)
	return a
}
