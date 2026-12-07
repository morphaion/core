// Package token defines the tokens of the Morph language (grammar part B)
// and their positions in the source.
package token

import "fmt"

// Kind is the kind of a token.
type Kind uint8

const (
	Illegal Kind = iota // a lexical error; Value holds the message
	EOF

	Name      // a word or a run of emoji, not reserved
	Reserved  // a reserved word (B.6); every other keyword is a Name
	Number    // 10_000, 0.5
	Percent   // 5%
	Money     // 10_000 EUR
	Duration  // 30m, 48h
	Version   // v4, v2.1
	RequestID // REQ-481
	Mention   // @john_doe
	String    // "text"; Value holds it unescaped

	LBrace   // {
	RBrace   // }
	LParen   // (
	RParen   // )
	LBracket // [
	RBracket // ]
	Colon    // :
	Comma    // ,
	Dot      // .
	Arrow    // ->
	Pipe     // |
	Question // ?
	Eq       // =
	NotEq    // !=
	Lt       // <
	LtEq     // <=
	Gt       // >
	GtEq     // >=
	Plus     // +
	Minus    // -
	Star     // *
	Slash    // /
	PercentSign
)

var names = [...]string{
	Illegal: "illegal", EOF: "end of file",
	Name: "name", Reserved: "reserved word", Number: "number", Percent: "percent", Money: "money",
	Duration: "duration", Version: "version", RequestID: "request ID", Mention: "mention", String: "string",
	LBrace: "{", RBrace: "}", LParen: "(", RParen: ")", LBracket: "[", RBracket: "]",
	Colon: ":", Comma: ",", Dot: ".", Arrow: "->", Pipe: "|", Question: "?",
	Eq: "=", NotEq: "!=", Lt: "<", LtEq: "<=", Gt: ">", GtEq: ">=",
	Plus: "+", Minus: "-", Star: "*", Slash: "/", PercentSign: "%",
}

func (k Kind) String() string {
	if int(k) < len(names) && names[k] != "" {
		return names[k]
	}
	return fmt.Sprintf("Kind(%d)", k)
}

// Pos is a position in a source file. Line and Col start at 1; Col counts
// Unicode code points, Offset counts bytes.
type Pos struct {
	File   string
	Offset int
	Line   int
	Col    int
}

func (p Pos) String() string { return fmt.Sprintf("%s:%d:%d", p.File, p.Line, p.Col) }

// Token is one token. Text is the source text it was read from; Value is
// the unescaped content of a string or the message of an Illegal token.
type Token struct {
	Kind  Kind
	Text  string
	Value string
	Pos   Pos
}

func (t Token) String() string {
	switch t.Kind {
	case EOF:
		return "end of file"
	case Illegal:
		return "illegal " + t.Value
	}
	return fmt.Sprintf("%s %q", t.Kind, t.Text)
}

// reserved are the words of B.6: they start a kernel definition or have a
// fixed meaning in every expression, so they are never names.
var reserved = map[string]bool{
	"module": true, "import": true,
	"type": true, "extend": true, "event": true,
	"relate": true, "rule": true, "derive": true,
	"sum": true, "count": true, "min": true, "max": true, "avg": true,
	"and": true, "or": true, "not": true,
	"self": true, "none": true, "true": true, "false": true,
}

// IsReserved reports whether a word is reserved (B.6).
func IsReserved(word string) bool { return reserved[word] }
