package ast

import (
	"github.com/morphaion/core/morph/keyword"
	"github.com/morphaion/core/morph/token"
)

// Expr is an expression (A.8).
type Expr interface {
	Node
	expr()
}

// Binary is X op Y for or, and, + - * /.
type Binary struct {
	Op   Op
	X, Y Expr
}

// Not is not X.
type Not struct {
	At token.Pos
	X  Expr
}

// Neg is -X.
type Neg struct {
	At token.Pos
	X  Expr
}

// Compare is X op Y for = != < <= > >=.
type Compare struct {
	Op   Op
	X, Y Expr
}

// In is X in Path, or X not in Path.
type In struct {
	X   Expr
	Not bool
	Set *Path
}

// Temporal is X within d [in|on calendar] of Path, or X for d.
type Temporal struct {
	X        Expr
	Op       Op           // OpWithin or OpFor
	Limit    Expr         // a duration literal, or a path to a Duration
	Clock    keyword.Word // keyword.In or keyword.On, or ""
	Calendar *QName
	Of       *Path
}

// Literal is a number, percent, money, duration, string, version,
// mention, request ID, none, true or false.
type Literal struct {
	Tok token.Token
}

// Path is a dotted path: self.owner.team.
type Path struct {
	Parts []Ident // the first may be "self"
}

// Call is Path(args).
type Call struct {
	Fn   *Path
	Args []Expr
}

// Distinct is the argument form distinct from Path.
type Distinct struct {
	At   token.Pos
	From *Path
}

// Aggregate is sum(x for v in path where … over last d).
type Aggregate struct {
	At    token.Pos
	Fn    keyword.Word // sum, count, min, max, avg or exists
	Value Expr
	Var   Ident
	In    *Path
	Where Expr
	Over  *token.Token // the duration after 'over last'
}

// PercentOf is 2% of amount.
type PercentOf struct {
	Percent token.Token
	X       Expr
}

// Paren is (X).
type Paren struct {
	At token.Pos
	X  Expr
}

func (n *Binary) Pos() token.Pos    { return n.X.Pos() }
func (n *Not) Pos() token.Pos       { return n.At }
func (n *Neg) Pos() token.Pos       { return n.At }
func (n *Compare) Pos() token.Pos   { return n.X.Pos() }
func (n *In) Pos() token.Pos        { return n.X.Pos() }
func (n *Temporal) Pos() token.Pos  { return n.X.Pos() }
func (n *Literal) Pos() token.Pos   { return n.Tok.Pos }
func (n *Path) Pos() token.Pos      { return n.Parts[0].At }
func (n *Call) Pos() token.Pos      { return n.Fn.Pos() }
func (n *Distinct) Pos() token.Pos  { return n.At }
func (n *Aggregate) Pos() token.Pos { return n.At }
func (n *PercentOf) Pos() token.Pos { return n.Percent.Pos }
func (n *Paren) Pos() token.Pos     { return n.At }

func (*Binary) expr()    {}
func (*Not) expr()       {}
func (*Neg) expr()       {}
func (*Compare) expr()   {}
func (*In) expr()        {}
func (*Temporal) expr()  {}
func (*Literal) expr()   {}
func (*Path) expr()      {}
func (*Call) expr()      {}
func (*Distinct) expr()  {}
func (*Aggregate) expr() {}
func (*PercentOf) expr() {}
func (*Paren) expr()     {}
