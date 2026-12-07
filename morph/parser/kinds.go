package parser

import (
	"github.com/morphaion/core/morph/ast"
	"github.com/morphaion/core/morph/keyword"
	"github.com/morphaion/core/morph/token"
)

// kindDef parses 'kind' DeclName String? (':' ('rule' | QName))? ('in' Place (',' Place)*)? '{' KindItem* '}'.
func (r *reader) kindDef(internal bool) *ast.KindDef {
	d := &ast.KindDef{At: r.next().Pos, Internal: internal, Name: r.declName()}
	if n := keyword.Word(d.Name.Name.Name); n == keyword.Kind || n == keyword.Internal {
		r.report(d.Name.Name.At, "no kind may be named "+d.Name.Name.Name)
	}
	if r.is(token.String) {
		s := r.str()
		d.Doc = &s
	}
	if r.accept(token.Colon) {
		var b ast.QName
		if t := r.cur(); isWord(t, keyword.Rule) {
			r.next()
			b = ast.QName{Parts: []ast.Ident{{At: t.Pos, Name: t.Text}}}
		} else {
			b = r.qname()
		}
		d.Base = &b
	}
	if r.acceptWord(keyword.In) {
		d.Places = append(d.Places, r.place())
		for r.accept(token.Comma) {
			d.Places = append(d.Places, r.place())
		}
	}
	r.expect(token.LBrace)
	for !r.is(token.RBrace) && !r.is(token.EOF) {
		d.Items = append(d.Items, r.kindItem())
	}
	r.expect(token.RBrace)
	return d
}

// place parses Place ::= 'module' | 'type' 'header'? | 'event' 'header'
// | 'rule' 'header'? | 'field' 'type'? | QName.
func (r *reader) place() ast.Place {
	t := r.cur()
	p := ast.Place{At: t.Pos}
	switch {
	case isWord(t, keyword.Module):
		r.next()
		p.Kind = ast.PlaceModule
	case isWord(t, keyword.Type):
		r.next()
		p.Kind = ast.PlaceType
		if r.acceptWord(keyword.Header) {
			p.Kind = ast.PlaceTypeHeader
		}
	case isWord(t, keyword.Event):
		r.next()
		r.expectWord(keyword.Header)
		p.Kind = ast.PlaceEventHeader
	case isWord(t, keyword.Rule):
		r.next()
		p.Kind = ast.PlaceRule
		if r.acceptWord(keyword.Header) {
			p.Kind = ast.PlaceRuleHeader
		}
	case isWord(t, keyword.Field):
		r.next()
		p.Kind = ast.PlaceField
		if r.acceptWord(keyword.Type) {
			p.Kind = ast.PlaceFieldType
		}
	default:
		q := r.qname()
		p.Kind, p.In = ast.PlaceInside, &q
	}
	return p
}

// itemWords start a kind item, so they end the pattern before them.
var itemWords = map[keyword.Word]ast.KindItemKind{
	keyword.Header: ast.ItemHeader, keyword.Once: ast.ItemOnce, keyword.Optional: ast.ItemOptional,
	keyword.Many: ast.ItemMany, keyword.Bare: ast.ItemBare, keyword.Native: ast.ItemNative, keyword.Means: ast.ItemMeans,
}

func (r *reader) atItemStart() bool {
	t := r.cur()
	if t.Kind != token.Name {
		return false
	}
	if keyword.Word(t.Text) == keyword.Body {
		return isWord(r.peek(), keyword.Inline)
	}
	_, ok := itemWords[keyword.Word(t.Text)]
	return ok
}

// kindItem parses KindItem.
func (r *reader) kindItem() ast.KindItem {
	t := r.cur()
	it := ast.KindItem{At: t.Pos}
	if !r.atItemStart() {
		r.fail("expected header, once, optional, many, body inline, bare, native or means, found %s", t)
	}
	r.next()
	if keyword.Word(t.Text) == keyword.Body {
		r.next()
		it.Kind = ast.ItemBodyInline
		return it
	}
	it.Kind = itemWords[keyword.Word(t.Text)]
	switch it.Kind {
	case ast.ItemBare:
	case ast.ItemNative:
		q := r.qname()
		v := r.expect(token.Version)
		it.Native, it.Version = &q, &v
	case ast.ItemMeans:
		r.expect(token.LBrace)
		for !r.is(token.RBrace) && !r.is(token.EOF) {
			it.Means = append(it.Means, r.definition())
		}
		r.expect(token.RBrace)
	default:
		it.Pattern = r.pattern(false)
		if len(it.Pattern) == 0 {
			r.fail("%s needs a pattern", t.Text)
		}
	}
	return it
}

// pattern parses PatternItem+ up to the next kind item, the end of the
// kind, or, inside a group, its closing parenthesis.
func (r *reader) pattern(inGroup bool) []ast.PatternItem {
	var items []ast.PatternItem
	for {
		switch {
		case r.is(token.EOF), r.is(token.RBrace), inGroup && r.is(token.RParen), !inGroup && r.atItemStart():
			return items
		}
		items = append(items, r.patternItem())
	}
}

// patternItem parses Name ':' Slot | Name | String | '(' PatternItem+ ')' ('?' | '*' | '+').
func (r *reader) patternItem() ast.PatternItem {
	t := r.cur()
	switch {
	case t.Kind == token.Name && r.peek().Kind == token.Colon:
		label := r.ident()
		r.next()
		return r.slotDecl(label)
	case t.Kind == token.Name || t.Kind == token.Reserved:
		r.next()
		return &ast.Keyword{Word: ast.Ident{At: t.Pos, Name: t.Text}}
	case t.Kind == token.String:
		return &ast.Symbol{Text: r.str()}
	case t.Kind == token.LParen:
		r.next()
		g := &ast.Group{At: t.Pos, Items: r.pattern(true)}
		if len(g.Items) == 0 {
			r.fail("an empty group")
		}
		r.expect(token.RParen)
		switch k := r.cur().Kind; k {
		case token.Question, token.Star, token.Plus:
			r.next()
			g.Repeat = k
		default:
			r.fail("a group ends with ?, * or +, found %s", r.cur())
		}
		return g
	}
	r.fail("expected a pattern item (label: Type, a keyword, \"symbol\" or a group), found %s", t)
	return nil
}

// slotDecl parses Slot ::= ('list' 'of')? QName ('|' QName)*.
func (r *reader) slotDecl(label ast.Ident) *ast.Slot {
	s := &ast.Slot{Label: label}
	if r.word(keyword.List) && isWord(r.peek(), keyword.Of) {
		r.next()
		r.next()
		s.List = true
	}
	s.Types = append(s.Types, r.qname())
	for r.accept(token.Pipe) {
		s.Types = append(s.Types, r.qname())
	}
	return s
}
