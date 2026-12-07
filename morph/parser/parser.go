// Package parser reads Morph source into a syntax tree: the kernel
// (grammar part A) by recursive descent with two tokens of lookahead, and
// instances of kinds through the Kinds port (part C).
package parser

import (
	"fmt"

	"github.com/morphaion/core/morph/ast"
	"github.com/morphaion/core/morph/diag"
	"github.com/morphaion/core/morph/keyword"
	"github.com/morphaion/core/morph/kinds"
	"github.com/morphaion/core/morph/lexer"
	"github.com/morphaion/core/morph/token"
)

// Resolver gives the kinds a file may use, once its imports are read.
// The loader implements it over the standard packages; NoKinds knows none.
type Resolver interface {
	Scope(imports []*ast.Import) (kinds.Scope, error)
}

// NoKinds is a Resolver with an empty scope: only the kernel parses.
type NoKinds struct{}

// Scope returns the empty scope.
func (NoKinds) Scope([]*ast.Import) (kinds.Scope, error) { return kinds.Empty(), nil }

// Parser parses one file.
type Parser interface {
	Parse(file string, src []byte) (*ast.File, error)
}

// maxErrors stops a file that is not Morph from flooding the output.
const maxErrors = 50

type parser struct {
	resolver Resolver
}

var _ Parser = (*parser)(nil)

// New returns a Parser that asks the resolver which kinds a file may use.
func New(resolver Resolver) Parser { return &parser{resolver: resolver} }

// Parse returns the tree and every syntax error, joined. The tree holds
// what could be read even when there are errors.
func (p *parser) Parse(file string, src []byte) (*ast.File, error) {
	r := &reader{scan: lexer.New(file, src), resolver: p.resolver, scope: kinds.Empty(), errs: diag.List{Max: maxErrors}}
	r.fill()
	f := r.file()
	return f, r.errs.Err()
}

// bailout unwinds a definition after an error; the file parse recovers
// and skips to the next definition.
type bailout struct{}

// reader is the state of one parse.
type reader struct {
	scan     lexer.Scanner
	resolver Resolver
	scope    kinds.Scope
	tok      [2]token.Token // the current token and the next one (LL(2))
	prev     token.Token
	errs     diag.List
	stops    []kinds.First // what ends an expression: clauses and items that may follow it
}

func (r *reader) fill() {
	r.tok[0] = r.lexNext()
	r.tok[1] = r.lexNext()
}

// lexNext returns the next token, turning lexical errors into syntax errors.
func (r *reader) lexNext() token.Token {
	for {
		t := r.scan.Next()
		if t.Kind != token.Illegal {
			return t
		}
		r.report(t.Pos, t.Value)
	}
}

func (r *reader) cur() token.Token  { return r.tok[0] }
func (r *reader) peek() token.Token { return r.tok[1] }

func (r *reader) next() token.Token {
	t := r.tok[0]
	r.prev = t
	r.tok[0], r.tok[1] = r.tok[1], r.lexNext()
	return t
}

func (r *reader) report(pos token.Pos, msg string) {
	r.errs.Add(pos, "%s", msg)
}

func (r *reader) fail(format string, args ...any) {
	r.report(r.cur().Pos, fmt.Sprintf(format, args...))
	panic(bailout{})
}

// is reports whether the current token is the given kind.
func (r *reader) is(k token.Kind) bool { return r.cur().Kind == k }

// isWord reports whether a token is the contextual keyword or reserved
// word w.
func isWord(t token.Token, w keyword.Word) bool {
	return (t.Kind == token.Name || t.Kind == token.Reserved) && t.Text == string(w)
}

func (r *reader) word(w keyword.Word) bool { return isWord(r.cur(), w) }

func (r *reader) accept(k token.Kind) bool {
	if r.is(k) {
		r.next()
		return true
	}
	return false
}

func (r *reader) acceptWord(w keyword.Word) bool {
	if r.word(w) {
		r.next()
		return true
	}
	return false
}

func (r *reader) expect(k token.Kind) token.Token {
	if !r.is(k) {
		r.fail("expected %s, found %s", k, r.cur())
	}
	return r.next()
}

func (r *reader) expectWord(w keyword.Word) token.Token {
	if !r.word(w) {
		r.fail("expected %q, found %s", w, r.cur())
	}
	return r.next()
}

func (r *reader) ident() ast.Ident {
	if t := r.cur(); t.Kind == token.Reserved && keyword.IsFuture(t.Text) {
		r.fail("%q is reserved for future use and cannot be a name", t.Text)
	}
	t := r.expect(token.Name)
	return ast.Ident{At: t.Pos, Name: t.Text}
}

func (r *reader) qname() ast.QName {
	q := ast.QName{Parts: []ast.Ident{r.ident()}}
	for r.is(token.Dot) && r.peek().Kind == token.Name {
		r.next()
		q.Parts = append(q.Parts, r.ident())
	}
	return q
}

func (r *reader) str() ast.String {
	t := r.expect(token.String)
	return ast.String{At: t.Pos, Value: t.Value}
}

// sync skips to the next token that starts a line at column 1, where the
// next definition is expected to begin.
func (r *reader) sync() {
	start := r.cur().Pos.Offset
	for !r.is(token.EOF) {
		t := r.cur()
		if t.Pos.Col == 1 && t.Pos.Offset != start && t.Kind != token.RBrace {
			return
		}
		r.next()
	}
}
