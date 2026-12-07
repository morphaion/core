package parser

import (
	"strconv"

	"github.com/morphaion/core/morph/ast"
	"github.com/morphaion/core/morph/keyword"
	"github.com/morphaion/core/morph/token"
)

// file parses File ::= LanguageVersion? ModuleDecl? Import* Definition*.
func (r *reader) file() *ast.File {
	f := &ast.File{At: r.cur().Pos}
	r.guard(func() {
		if r.word(keyword.Morph) && r.peek().Kind == token.Version {
			r.next()
			v := r.next()
			f.Language = &v
		}
		if r.word(keyword.Module) {
			f.Module = r.module()
		}
		for r.word(keyword.Import) {
			f.Imports = append(f.Imports, r.importLine())
		}
	})
	r.resolve(f)
	for !r.is(token.EOF) {
		if d := r.guardDef(); d != nil {
			f.Defs = append(f.Defs, d)
		}
	}
	return f
}

// resolve asks for the kinds the file's imports bring. A package that
// does not load is reported at the file's first import; the kinds that
// did load stay usable.
func (r *reader) resolve(f *ast.File) {
	scope, err := r.resolver.Scope(f.Imports)
	if scope != nil {
		r.scope = scope
	}
	if err != nil {
		at := f.At
		if len(f.Imports) > 0 {
			at = f.Imports[0].At
		}
		r.report(at, err.Error())
	}
}

// guard runs a parse step and, after a syntax error, skips to the next
// definition.
func (r *reader) guard(step func()) (ok bool) {
	defer func() {
		if e := recover(); e != nil {
			if _, is := e.(bailout); !is {
				panic(e)
			}
			r.sync()
			ok = false
		}
	}()
	step()
	return true
}

func (r *reader) guardDef() (d ast.Def) {
	r.guard(func() { d = r.definition() })
	return d
}

// module parses ModuleDecl ::= 'module' QName ('layer' Integer)? Origin? ('owner' Actor)?.
func (r *reader) module() *ast.Module {
	m := &ast.Module{At: r.next().Pos, Name: r.qname()}
	if r.acceptWord(keyword.Layer) {
		t := r.expect(token.Number)
		n, err := strconv.Atoi(t.Text)
		if err != nil || n < 1 {
			r.report(t.Pos, "a layer is a whole number from 1 (layer 0 is the kernel)")
		}
		m.Layer = n
	}
	m.Origin = r.origin()
	if r.acceptWord(keyword.Owner) {
		m.Owner = r.actor()
	}
	return m
}

// importLine parses Import ::= 'import' QName ('as' Name)?.
func (r *reader) importLine() *ast.Import {
	im := &ast.Import{At: r.next().Pos, Path: r.qname()}
	if r.acceptWord(keyword.As) {
		a := r.ident()
		im.Alias = &a
	}
	return im
}

// declName parses DeclName ::= Name ('as' Name)? Origin?.
func (r *reader) declName() ast.DeclName {
	d := ast.DeclName{Name: r.ident()}
	if r.word(keyword.As) && r.peek().Kind == token.Name {
		r.next()
		a := r.ident()
		d.Alias = &a
	}
	d.Origin = r.origin()
	return d
}

// origin parses Origin, or returns nil when none is written.
func (r *reader) origin() *ast.Origin {
	if !isWord(r.peek(), keyword.From) {
		return nil
	}
	o := &ast.Origin{At: r.cur().Pos}
	switch {
	case r.word(keyword.Renamed):
		r.next()
		r.next()
		o.Kind, o.From = ast.Renamed, []ast.QName{r.qname()}
	case r.word(keyword.Merged):
		r.next()
		r.next()
		o.Kind = ast.Merged
		r.expect(token.LBracket)
		o.From = append(o.From, r.qname())
		for r.accept(token.Comma) {
			o.From = append(o.From, r.qname())
		}
		r.expect(token.RBracket)
		if len(o.From) < 2 {
			r.report(o.At, "merged from names at least two definitions")
		}
	case r.word(keyword.Split):
		r.next()
		r.next()
		o.Kind, o.From = ast.Split, []ast.QName{r.qname()}
		if r.acceptWord(keyword.Where) {
			o.Where = r.expr()
		}
	default:
		return nil
	}
	return o
}

// actor parses Actor ::= Mention | 'agent' '(' Name ')' | 'role' '(' Name ')' | QName.
func (r *reader) actor() ast.Actor {
	switch t := r.cur(); {
	case t.Kind == token.Mention:
		r.next()
		return &ast.Mention{At: t.Pos, Name: t.Text[1:]}
	case isWord(t, keyword.Agent) && r.peek().Kind == token.LParen:
		r.next()
		r.next()
		a := &ast.Agent{At: t.Pos, Name: r.ident()}
		r.expect(token.RParen)
		return a
	case isWord(t, keyword.Role) && r.peek().Kind == token.LParen:
		r.next()
		r.next()
		a := &ast.Role{At: t.Pos, Name: r.ident()}
		r.expect(token.RParen)
		return a
	case t.Kind == token.Name:
		return &ast.Collective{Name: r.qname()}
	}
	r.fail("expected an actor (@name, agent(…), role(…) or a board), found %s", r.cur())
	return nil
}
