// Package kinds compiles kind declarations (grammar C.1) into the form
// the parser matches instances against, and checks that every package
// keeps the language LL(2): headers of a kind, and the clauses and nested
// instances inside one, are told apart by their first two tokens.
package kinds

import (
	"github.com/morphaion/core/morph/ast"
	"github.com/morphaion/core/morph/token"
)

// Kind is a compiled kind declaration.
type Kind struct {
	At       token.Pos
	Module   string // the package that declares it
	Name     string
	Doc      string
	Internal bool
	Bare     bool
	Inline   bool    // 'body inline': clauses follow the header directly
	Places   []Place // empty for a bare kind
	Base     string  // "rule", or the full name of the kind whose clauses it takes
	Rule     bool    // takes the kernel rule's clauses, directly or through its base
	Headers  []Pattern
	Clauses  []Clause // its own, then those of its base
	Native   string   // the engine capability, or ""
	Version  string   // its version
	Means    []ast.Def
	First    First // what an instance starts with: its name, then a header
}

// FullName is the kind's name qualified by its package.
func (k *Kind) FullName() string { return k.Module + "." + k.Name }

// Place is where instances of a kind may be written.
type Place struct {
	At ast.PlaceKind
	In *Kind // for ast.PlaceInside
}

// Count is how often a clause may appear.
type Count uint8

const (
	Once Count = iota + 1
	Optional
	Many
)

// Clause is a clause of a kind.
type Clause struct {
	At      token.Pos
	Count   Count
	Pattern Pattern
	Kernel  bool // one of the kernel rule's clauses, taken through ': rule'
}

// Pattern is a header or a clause: keywords, symbols, slots and groups.
type Pattern struct {
	At    token.Pos
	Items []Item
	First First // what the pattern starts with
}

// Item is one item of a pattern.
type Item interface{ item() }

// Keyword is a word the pattern expects. It may be a reserved word.
type Keyword struct{ Word string }

// Symbol is a literal symbol, such as "->", with the token it lexes to.
type Symbol struct {
	Text string
	Tok  token.Kind
}

// Category is one of the kernel's slot categories (grammar C.1).
type Category uint8

const (
	Name Category = iota + 1
	DeclName
	QName
	Path
	Expr
	Actor
	Duration
	Number
	Integer
	Percent
	Money
	String
	Version
	RequestID
	Block
)

var categories = map[string]Category{
	"Name": Name, "DeclName": DeclName, "QName": QName, "Path": Path, "Expr": Expr, "Actor": Actor,
	"Duration": Duration, "Number": Number, "Integer": Integer, "Percent": Percent, "Money": Money,
	"String": String, "Version": Version, "RequestId": RequestID, "Block": Block,
}

// Slot is a labelled value of a pattern. Exactly one of Category, Kind,
// Type and Words says what it takes.
type Slot struct {
	At       token.Pos
	Label    string
	List     bool     // a list, written with commas
	Category Category // a kernel category
	Kind     *Kind    // an instance of a kind, written in place
	Type     string   // a reference to a definition of this type
	Words    []string // one of these words
}

// Repeat is how often a group may match.
type Repeat uint8

const (
	ZeroOrOne Repeat = iota + 1
	ZeroOrMore
	OneOrMore
)

// Group is a group of items, optional or repeated.
type Group struct {
	Items  []Item
	Repeat Repeat
	First  First // what one round of the group starts with
}

func (Keyword) item() {}
func (Symbol) item()  {}
func (*Slot) item()   {}
func (*Group) item()  {}
