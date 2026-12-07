// Package ast holds the syntax tree of a Morph file: typed nodes for the
// kernel (grammar part A), kind declarations (C.1) and one generic node
// for every instance of a kind (C.2).
package ast

import (
	"github.com/morphaion/core/morph/keyword"
	"github.com/morphaion/core/morph/token"
)

// Node is any node of the tree.
type Node interface {
	Pos() token.Pos
}

// Ident is a name as written.
type Ident struct {
	At   token.Pos
	Name string
}

// QName is a name qualified by its module: billing.Invoice.
type QName struct {
	Parts []Ident
}

// String is a string literal, unescaped.
type String struct {
	At    token.Pos
	Value string
}

// File is one source file (A.1).
type File struct {
	At       token.Pos
	Language *token.Token // the version after 'morph', if written
	Module   *Module
	Imports  []*Import
	Defs     []Def
}

// Module is the module line.
type Module struct {
	At     token.Pos
	Name   QName
	Layer  int // 0 when no layer is written; packages are 1 or higher
	Origin *Origin
	Owner  Actor
}

// Import is one import line.
type Import struct {
	At    token.Pos
	Path  QName
	Alias *Ident
}

// DeclName is a name where it is declared, with an alias and origin (A.2).
type DeclName struct {
	Name   Ident
	Alias  *Ident
	Origin *Origin
}

// OriginKind says how a definition came from earlier ones.
type OriginKind uint8

const (
	Renamed OriginKind = iota + 1
	Merged
	Split
)

// Origin is renamed from, merged from or split from.
type Origin struct {
	At    token.Pos
	Kind  OriginKind
	From  []QName
	Where Expr // split from … where, or nil
}

// Def is a definition at the top of a file or inside a kind's means.
type Def interface {
	Node
	def()
}

// TypeDef is a type (A.3).
type TypeDef struct {
	At       token.Pos
	Internal bool
	Name     DeclName
	Doc      *String
	Parent   *QName
	Header   []*Instance
	Members  []Member
}

// ExtendDef adds members to a type declared elsewhere.
type ExtendDef struct {
	At       token.Pos
	Internal bool
	Target   QName
	Members  []Member
}

// Member is a field or an instance among a type's members.
type Member interface {
	Node
	member()
}

// Field is a declared field.
type Field struct {
	Name      DeclName
	Type      FieldType
	Extension []*Instance
}

// FieldType is a type reference, open, or an instance of a kind.
type FieldType interface {
	Node
	fieldType()
}

// TypeRef refers to a type, possibly as a set or list.
type TypeRef struct {
	At         token.Pos
	Collection keyword.Word // "", keyword.Set or keyword.List
	Name       QName
}

// Open allows untyped key-value pairs.
type Open struct{ At token.Pos }

// EventDef is an event type (A.4).
type EventDef struct {
	At       token.Pos
	Internal bool
	Name     DeclName
	Header   []*Instance
	Fields   []*Field
}

// RelationDef is a relation type (A.5).
type RelationDef struct {
	At       token.Pos
	Internal bool
	Name     DeclName
	From, To QName
	Header   []*Instance
	Fields   []*Field
}

// RuleDef is a rule (A.6).
type RuleDef struct {
	At       token.Pos
	Internal bool
	Name     DeclName
	On       QName
	Header   []*Instance
	Clauses  []RuleClause
}

// RuleClause is when, require, because, or an instance.
type RuleClause interface {
	Node
	ruleClause()
}

// When is a rule's condition.
type When struct {
	At   token.Pos
	Cond Expr
}

// Require is what a rule requires.
type Require struct {
	At   token.Pos
	Cond Expr
}

// Because is a rule's rationale.
type Because struct {
	At     token.Pos
	Reason String
}

// DeriveDef is a derived relation.
type DeriveDef struct {
	At       token.Pos
	Internal bool
	Name     DeclName
	Params   []Param
	Body     Expr
}

// Param is a parameter of a derivation; without a type it is a constant.
type Param struct {
	Name Ident
	Type *QName
}

// Actor is who may act (A.7).
type Actor interface {
	Node
	actor()
}

// Mention is a person: @john_doe.
type Mention struct {
	At   token.Pos
	Name string // without the @
}

// Agent is agent(Name); Role is role(Name).
type Agent struct {
	At   token.Pos
	Name Ident
}

// Role is anyone holding a role.
type Role struct {
	At   token.Pos
	Name Ident
}

// Collective is a board or another collective actor, by name.
type Collective struct {
	Name QName
}

// KindDef declares a kind (C.1).
type KindDef struct {
	At       token.Pos
	Internal bool
	Name     DeclName
	Doc      *String
	Base     *QName // ': rule': the kind takes every clause of this kind
	Places   []Place
	Items    []KindItem
}

// PlaceKind is where instances of a kind may be written.
type PlaceKind uint8

const (
	PlaceModule PlaceKind = iota + 1
	PlaceType
	PlaceTypeHeader
	PlaceEventHeader
	PlaceRule
	PlaceRuleHeader
	PlaceField
	PlaceFieldType
	PlaceInside // inside an instance of the kind named in Place.Kind
)

// Place is one place a kind may stand.
type Place struct {
	At   token.Pos
	Kind PlaceKind
	In   *QName // for PlaceInside
}

// KindItemKind is the sort of a kind item.
type KindItemKind uint8

const (
	ItemHeader KindItemKind = iota + 1
	ItemOnce
	ItemOptional
	ItemMany
	ItemBodyInline
	ItemBare
	ItemNative
	ItemMeans
)

// KindItem is one line of a kind declaration.
type KindItem struct {
	At      token.Pos
	Kind    KindItemKind
	Pattern []PatternItem // header, once, optional, many
	Native  *QName        // native capability
	Version *token.Token  // its version
	Means   []Def         // means { … }
}

// PatternItem is a slot, a contextual keyword, a literal symbol or a group.
type PatternItem interface {
	Node
	patternItem()
}

// Slot is a labelled hole in a pattern: label: list of Type | Other.
type Slot struct {
	Label Ident
	List  bool
	Types []QName // one type, or a choice of words
}

// Keyword is a contextual keyword of a pattern.
type Keyword struct {
	Word Ident
}

// Symbol is a literal symbol, written as a string: "->".
type Symbol struct {
	Text String
}

// Group is ( … ) followed by ?, * or +.
type Group struct {
	At     token.Pos
	Items  []PatternItem
	Repeat token.Kind // token.Question, token.Star or token.Plus
}

// Instance is an instance of a kind (C.2), matched against the kind's
// compiled patterns.
type Instance struct {
	At      token.Pos
	Kind    QName          // the kind's name as written; empty for a bare kind
	Full    string         // the resolved kind, qualified by its package
	Header  int            // which header matched, from 1; 0 when the kind has none
	Slots   []SlotValue    // the header's slots
	Clauses []*ClauseValue // in source order
	Nested  []*Instance    // instances of kinds placed inside this one
}

// ClauseValue is one clause written in an instance.
type ClauseValue struct {
	At     token.Pos
	Clause string // the clause, by its leading keywords: 'requires'
	Slots  []SlotValue
}

// SlotValue is what an instance wrote for one slot of its kind. A slot in
// a list or a repeated group collects every value, in order.
type SlotValue struct {
	Label  string
	Values []Node
}

func (n *Ident) Pos() token.Pos       { return n.At }
func (n QName) Pos() token.Pos        { return n.Parts[0].At }
func (n *String) Pos() token.Pos      { return n.At }
func (n *File) Pos() token.Pos        { return n.At }
func (n *Module) Pos() token.Pos      { return n.At }
func (n *Import) Pos() token.Pos      { return n.At }
func (n *Origin) Pos() token.Pos      { return n.At }
func (n *TypeDef) Pos() token.Pos     { return n.At }
func (n *ExtendDef) Pos() token.Pos   { return n.At }
func (n *Field) Pos() token.Pos       { return n.Name.Name.At }
func (n *TypeRef) Pos() token.Pos     { return n.At }
func (n *Open) Pos() token.Pos        { return n.At }
func (n *EventDef) Pos() token.Pos    { return n.At }
func (n *RelationDef) Pos() token.Pos { return n.At }
func (n *RuleDef) Pos() token.Pos     { return n.At }
func (n *When) Pos() token.Pos        { return n.At }
func (n *Require) Pos() token.Pos     { return n.At }
func (n *Because) Pos() token.Pos     { return n.At }
func (n *DeriveDef) Pos() token.Pos   { return n.At }
func (n *Mention) Pos() token.Pos     { return n.At }
func (n *Agent) Pos() token.Pos       { return n.At }
func (n *Role) Pos() token.Pos        { return n.At }
func (n *Collective) Pos() token.Pos  { return n.Name.Pos() }
func (n *KindDef) Pos() token.Pos     { return n.At }
func (n *Slot) Pos() token.Pos        { return n.Label.At }
func (n *Keyword) Pos() token.Pos     { return n.Word.At }
func (n *Symbol) Pos() token.Pos      { return n.Text.At }
func (n *Group) Pos() token.Pos       { return n.At }
func (n *Instance) Pos() token.Pos    { return n.At }
func (n *ClauseValue) Pos() token.Pos { return n.At }
func (n *DeclName) Pos() token.Pos    { return n.Name.At }

func (*TypeDef) def()     {}
func (*ExtendDef) def()   {}
func (*EventDef) def()    {}
func (*RelationDef) def() {}
func (*RuleDef) def()     {}
func (*DeriveDef) def()   {}
func (*KindDef) def()     {}
func (*Instance) def()    {}

func (*Field) member()    {}
func (*Instance) member() {}

func (*TypeRef) fieldType()  {}
func (*Open) fieldType()     {}
func (*Instance) fieldType() {}

func (*When) ruleClause()     {}
func (*Require) ruleClause()  {}
func (*Because) ruleClause()  {}
func (*Instance) ruleClause() {}

func (*Mention) actor()    {}
func (*Agent) actor()      {}
func (*Role) actor()       {}
func (*Collective) actor() {}

func (*Slot) patternItem()    {}
func (*Keyword) patternItem() {}
func (*Symbol) patternItem()  {}
func (*Group) patternItem()   {}
