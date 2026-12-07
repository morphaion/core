package parser

import (
	"fmt"

	"github.com/morphaion/core/morph/ast"
	"github.com/morphaion/core/morph/keyword"
	"github.com/morphaion/core/morph/token"
)

// definition parses Definition ::= 'internal'? DefinitionBody.
func (r *reader) definition() ast.Def {
	internal := false
	// LL(2): 'internal' before a definition marks it; otherwise it is a name.
	if r.word(keyword.Internal) && (r.peek().Kind == token.Reserved || r.peek().Kind == token.Name) {
		r.next()
		internal = true
	}
	t := r.cur()
	switch {
	case isWord(t, keyword.Type):
		return r.typeDef(internal)
	case isWord(t, keyword.Extend):
		return r.extendDef(internal)
	case isWord(t, keyword.Event):
		return r.eventDef(internal)
	case isWord(t, keyword.Relate):
		return r.relationDef(internal)
	case isWord(t, keyword.Rule):
		return r.ruleDef(internal)
	case isWord(t, keyword.Derive):
		return r.deriveDef(internal)
	case isWord(t, keyword.Kind) && r.peek().Kind == token.Name:
		return r.kindDef(internal)
	case t.Kind == token.Name && r.scope.At(ast.PlaceModule, t.Text) != nil:
		return r.instance(r.scope.At(ast.PlaceModule, t.Text))
	case t.Kind == token.Name:
		r.unknown(t, "as a definition", fmt.Sprintf("unknown definition %q: not a kernel definition, and no imported package declares a kind of that name", t.Text))
	}
	r.fail("expected a definition, found %s", t)
	return nil
}

// typeDef parses 'type' DeclName String? (':' QName)? Extension* '{' Member* '}'.
func (r *reader) typeDef(internal bool) *ast.TypeDef {
	d := &ast.TypeDef{At: r.next().Pos, Internal: internal, Name: r.declName()}
	if r.is(token.String) {
		s := r.str()
		d.Doc = &s
	}
	if r.accept(token.Colon) {
		q := r.qname()
		d.Parent = &q
	}
	d.Header = r.extensions(ast.PlaceTypeHeader)
	d.Members = r.members()
	return d
}

// extendDef parses 'extend' QName '{' Member* '}'.
func (r *reader) extendDef(internal bool) *ast.ExtendDef {
	return &ast.ExtendDef{At: r.next().Pos, Internal: internal, Target: r.qname(), Members: r.members()}
}

func (r *reader) members() []ast.Member {
	r.expect(token.LBrace)
	var ms []ast.Member
	for !r.is(token.RBrace) && !r.is(token.EOF) {
		ms = append(ms, r.member())
	}
	r.expect(token.RBrace)
	return ms
}

// member parses Member ::= Field | Extension. LL(2): a name followed by
// ':' (or by 'as' or an origin) is a field.
func (r *reader) member() ast.Member {
	t := r.cur()
	if t.Kind == token.Reserved && keyword.IsFuture(t.Text) {
		r.ident() // reports the word as reserved for future use
	}
	if t.Kind == token.Name && r.startsField() {
		return r.field(ast.PlaceField)
	}
	if k := r.kindAt(ast.PlaceType); k != nil {
		return r.instance(k)
	}
	if t.Kind == token.Name {
		r.unknown(t, "among a type's members", fmt.Sprintf("expected a field (name: Type) or a kind placed among the members, found %s", t))
	}
	r.fail("expected a field (name: Type) or a kind placed among the members, found %s", t)
	return nil
}

func (r *reader) startsField() bool {
	n := r.peek()
	return n.Kind == token.Colon || isWord(n, keyword.As) || isWord(n, keyword.Renamed) || isWord(n, keyword.Merged) || isWord(n, keyword.Split)
}

// field parses Field ::= DeclName ':' FieldType Extension*.
func (r *reader) field(place ast.PlaceKind) *ast.Field {
	f := &ast.Field{Name: r.declName()}
	r.expect(token.Colon)
	f.Type = r.fieldType()
	// An extension after the field is a kind placed on fields; a name
	// followed by ':' is the next field.
	for r.peek().Kind != token.Colon && r.kindAt(place) != nil {
		f.Extension = append(f.Extension, r.instance(r.kindAt(place)))
	}
	return f
}

// fieldType parses FieldType ::= TypeRef | 'open' | Extension.
func (r *reader) fieldType() ast.FieldType {
	t := r.cur()
	switch {
	case r.kindAt(ast.PlaceFieldType) != nil:
		return r.instance(r.kindAt(ast.PlaceFieldType))
	case isWord(t, keyword.Open):
		r.next()
		return &ast.Open{At: t.Pos}
	case (isWord(t, keyword.Set) || isWord(t, keyword.List)) && isWord(r.peek(), keyword.Of):
		r.next()
		r.next()
		return &ast.TypeRef{At: t.Pos, Collection: keyword.Word(t.Text), Name: r.qname()}
	}
	return &ast.TypeRef{At: t.Pos, Name: r.qname()}
}

// eventDef parses 'event' DeclName Extension* '{' Field* '}'.
func (r *reader) eventDef(internal bool) *ast.EventDef {
	d := &ast.EventDef{At: r.next().Pos, Internal: internal, Name: r.declName()}
	d.Header = r.extensions(ast.PlaceEventHeader)
	d.Fields = r.fieldBlock()
	return d
}

func (r *reader) fieldBlock() []*ast.Field {
	r.expect(token.LBrace)
	var fs []*ast.Field
	for !r.is(token.RBrace) && !r.is(token.EOF) {
		fs = append(fs, r.field(ast.PlaceField))
	}
	r.expect(token.RBrace)
	return fs
}

// relationDef parses 'relate' DeclName ':' QName '->' QName Extension* ('{' Field* '}')?.
func (r *reader) relationDef(internal bool) *ast.RelationDef {
	d := &ast.RelationDef{At: r.next().Pos, Internal: internal, Name: r.declName()}
	r.expect(token.Colon)
	d.From = r.qname()
	r.expect(token.Arrow)
	d.To = r.qname()
	d.Header = r.extensions(ast.PlaceTypeHeader)
	if r.is(token.LBrace) {
		d.Fields = r.fieldBlock()
	}
	return d
}

// ruleDef parses 'rule' DeclName 'on' QName Extension* '{' RuleClause* '}'.
func (r *reader) ruleDef(internal bool) *ast.RuleDef {
	d := &ast.RuleDef{At: r.next().Pos, Internal: internal, Name: r.declName()}
	r.expectWord(keyword.On)
	d.On = r.qname()
	d.Header = r.extensions(ast.PlaceRuleHeader)
	r.expect(token.LBrace)
	for !r.is(token.RBrace) && !r.is(token.EOF) {
		d.Clauses = append(d.Clauses, r.ruleClause())
	}
	r.expect(token.RBrace)
	return d
}

// ruleClause parses RuleClause ::= 'when' Expr | 'require' Expr | 'because' String | Extension.
func (r *reader) ruleClause() ast.RuleClause {
	t := r.cur()
	switch {
	case isWord(t, keyword.When):
		r.next()
		return &ast.When{At: t.Pos, Cond: r.expr()}
	case isWord(t, keyword.Require):
		r.next()
		return &ast.Require{At: t.Pos, Cond: r.expr()}
	case isWord(t, keyword.Because):
		r.next()
		return &ast.Because{At: t.Pos, Reason: r.str()}
	case r.kindAt(ast.PlaceRule) != nil:
		return r.instance(r.kindAt(ast.PlaceRule))
	case t.Kind == token.Name:
		r.unknown(t, "among a rule's clauses", fmt.Sprintf("expected when, require, because or a kind placed among a rule's clauses, found %s", t))
	}
	r.fail("expected when, require, because or a kind placed among a rule's clauses, found %s", t)
	return nil
}

// deriveDef parses 'derive' DeclName '(' Param (',' Param)* ')' '{' Expr '}'.
func (r *reader) deriveDef(internal bool) *ast.DeriveDef {
	d := &ast.DeriveDef{At: r.next().Pos, Internal: internal, Name: r.declName()}
	r.expect(token.LParen)
	d.Params = append(d.Params, r.param())
	for r.accept(token.Comma) {
		d.Params = append(d.Params, r.param())
	}
	r.expect(token.RParen)
	r.expect(token.LBrace)
	d.Body = r.expr()
	r.expect(token.RBrace)
	return d
}

func (r *reader) param() ast.Param {
	p := ast.Param{Name: r.ident()}
	if r.accept(token.Colon) {
		q := r.qname()
		p.Type = &q
	}
	return p
}

// extensions parses Extension* at a header place: names of kinds that
// may stand there.
func (r *reader) extensions(place ast.PlaceKind) []*ast.Instance {
	var out []*ast.Instance
	for k := r.kindAt(place); k != nil; k = r.kindAt(place) {
		out = append(out, r.instance(k))
	}
	return out
}
