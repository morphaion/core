package lexer

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/morphaion/core/morph/keyword"
	"github.com/morphaion/core/morph/token"
)

// Scanner yields the tokens of one source file, then EOF forever.
type Scanner interface {
	Next() token.Token
}

type scanner struct {
	file string
	src  string
	off  int // byte offset of the next rune
	line int
	col  int
}

var _ Scanner = (*scanner)(nil)

// New returns a Scanner over src. The file name is used in positions.
// Source text is expected in Unicode NFC (B.1); it is not normalized here.
func New(file string, src []byte) Scanner {
	return &scanner{file: file, src: string(src), line: 1, col: 1}
}

// All returns every token of src up to and including EOF.
func All(file string, src []byte) []token.Token {
	s := New(file, src)
	var out []token.Token
	for {
		t := s.Next()
		out = append(out, t)
		if t.Kind == token.EOF {
			return out
		}
	}
}

func (s *scanner) Next() token.Token {
	s.skipSpaceAndComments()
	start := s.pos()
	if s.off >= len(s.src) {
		return token.Token{Kind: token.EOF, Pos: start}
	}
	kind, value := s.scan()
	return token.Token{Kind: kind, Text: s.src[start.Offset:s.off], Value: value, Pos: start}
}

func (s *scanner) pos() token.Pos {
	return token.Pos{File: s.file, Offset: s.off, Line: s.line, Col: s.col}
}

// peek returns the rune at byte offset off and its width; 0 at the end.
func (s *scanner) peekAt(off int) (rune, int) {
	if off >= len(s.src) {
		return 0, 0
	}
	r, w := utf8.DecodeRuneInString(s.src[off:])
	return r, w
}

func (s *scanner) peek() rune { r, _ := s.peekAt(s.off); return r }

func (s *scanner) advance() rune {
	r, w := s.peekAt(s.off)
	if w == 0 {
		return 0
	}
	s.off += w
	if r == '\n' {
		s.line, s.col = s.line+1, 1
	} else {
		s.col++
	}
	return r
}

func (s *scanner) skipSpaceAndComments() {
	for s.off < len(s.src) {
		switch s.peek() {
		case ' ', '\t', '\n', '\r':
			s.advance()
		case '#':
			for s.off < len(s.src) && s.peek() != '\n' {
				s.advance()
			}
		default:
			return
		}
	}
}

// scan reads one token at the current offset and returns its kind and,
// for strings and errors, its value.
func (s *scanner) scan() (token.Kind, string) {
	r := s.peek()
	switch {
	case isDigit(r):
		if s.keycapAt(s.off) {
			return s.emojiRun()
		}
		return s.number()
	case r == '_' || isXIDStart(r):
		return s.word()
	case s.emojiAt(s.off):
		return s.emojiRun()
	case r == '"':
		return s.str()
	case r == '@':
		s.advance()
		if !isXIDStart(s.peek()) && s.peek() != '_' {
			return token.Illegal, "a mention needs a name after @"
		}
		s.wordRunes()
		// A hyphen joins two runs of word characters: @arch-lead.
		for s.peek() == '-' {
			if next, _ := s.peekAt(s.off + 1); !isXIDContinue(next) {
				break
			}
			s.advance()
			s.wordRunes()
		}
		return token.Mention, ""
	}
	return s.symbol()
}

func (s *scanner) symbol() (token.Kind, string) {
	r := s.advance()
	two := func(next rune, pair, single token.Kind) (token.Kind, string) {
		if s.peek() == next {
			s.advance()
			return pair, ""
		}
		return single, ""
	}
	switch r {
	case '{':
		return token.LBrace, ""
	case '}':
		return token.RBrace, ""
	case '(':
		return token.LParen, ""
	case ')':
		return token.RParen, ""
	case '[':
		return token.LBracket, ""
	case ']':
		return token.RBracket, ""
	case ':':
		return token.Colon, ""
	case ',':
		return token.Comma, ""
	case '.':
		return token.Dot, ""
	case '|':
		return token.Pipe, ""
	case '?':
		return token.Question, ""
	case '=':
		return token.Eq, ""
	case '+':
		return token.Plus, ""
	case '*':
		return token.Star, ""
	case '/':
		return token.Slash, ""
	case '%':
		return token.PercentSign, ""
	case '-':
		return two('>', token.Arrow, token.Minus)
	case '<':
		return two('=', token.LtEq, token.Lt)
	case '>':
		return two('=', token.GtEq, token.Gt)
	case '!':
		if s.peek() == '=' {
			s.advance()
			return token.NotEq, ""
		}
		return token.Illegal, "'!' is only used in '!='"
	}
	return token.Illegal, fmt.Sprintf("unexpected character %q", r)
}

// word reads a word and classifies it: reserved word, version, request ID
// or name (B.2, B.4, B.6).
func (s *scanner) word() (token.Kind, string) {
	start := s.off
	s.wordRunes()
	w := s.src[start:s.off]
	switch {
	case isVersion(w):
		// v2.1: the dotted parts belong to the version.
		for s.peek() == '.' {
			if r, _ := s.peekAt(s.off + 1); !isDigit(r) {
				break
			}
			s.advance()
			for isDigit(s.peek()) {
				s.advance()
			}
		}
		return token.Version, ""
	case isUpperASCII(w) && s.peek() == '-':
		if r, _ := s.peekAt(s.off + 1); isDigit(r) {
			s.advance()
			for isDigit(s.peek()) {
				s.advance()
			}
			return token.RequestID, ""
		}
	case keyword.IsReserved(w):
		return token.Reserved, ""
	}
	return token.Name, ""
}

func (s *scanner) wordRunes() {
	for isXIDContinue(s.peek()) {
		s.advance()
	}
}

// number reads a number and what may follow it without a break: a
// percent sign, a duration unit, or a currency code after one space (B.3).
func (s *scanner) number() (token.Kind, string) {
	if msg := s.digits(); msg != "" {
		return token.Illegal, msg
	}
	if s.peek() == '.' {
		if r, _ := s.peekAt(s.off + 1); isDigit(r) {
			s.advance()
			if msg := s.digits(); msg != "" {
				return token.Illegal, msg
			}
		}
	}
	switch r := s.peek(); {
	case r == '%':
		s.advance()
		return token.Percent, ""
	case isXIDContinue(r):
		start := s.off
		s.wordRunes()
		if msg := durationUnits(s.src[start:s.off]); msg != "" {
			return token.Illegal, msg
		}
		return token.Duration, ""
	case r == ' ' || r == '\t':
		if code, ok := s.currencyAfter(s.off); ok {
			for s.off < code {
				s.advance()
			}
			return token.Money, ""
		}
	}
	return token.Number, ""
}

// digits reads Digit ( '_'? Digit )*.
func (s *scanner) digits() string {
	for {
		for isDigit(s.peek()) {
			s.advance()
		}
		if s.peek() != '_' {
			return ""
		}
		if r, _ := s.peekAt(s.off + 1); !isDigit(r) {
			s.advance()
			return "'_' in a number must stand between two digits"
		}
		s.advance()
	}
}

// currencyAfter reports whether whitespace at off is followed by an ISO
// 4217 code (three capital letters ending a word), and returns the offset
// after the code.
func (s *scanner) currencyAfter(off int) (int, bool) {
	for off < len(s.src) && (s.src[off] == ' ' || s.src[off] == '\t') {
		off++
	}
	if off+3 > len(s.src) || !isUpperASCII(s.src[off:off+3]) {
		return 0, false
	}
	if r, _ := s.peekAt(off + 3); isXIDContinue(r) {
		return 0, false
	}
	return off + 3, true
}

// str reads a string with its escapes (B.5) and returns its value.
func (s *scanner) str() (token.Kind, string) {
	s.advance() // the opening quote
	var b strings.Builder
	for {
		r := s.peek()
		switch {
		case s.off >= len(s.src) || r == '\n':
			return token.Illegal, "string is not closed on its line"
		case r == '"':
			s.advance()
			return token.String, b.String()
		case r == '\\':
			s.advance()
			if msg := s.escape(&b); msg != "" {
				return token.Illegal, msg
			}
		default:
			b.WriteRune(s.advance())
		}
	}
}

func (s *scanner) escape(b *strings.Builder) string {
	switch r := s.advance(); r {
	case '"', '\\':
		b.WriteRune(r)
	case 'n':
		b.WriteByte('\n')
	case 't':
		b.WriteByte('\t')
	case 'u':
		if s.advance() != '{' {
			return `\u needs braces: \u{1F44D}`
		}
		start := s.off
		for isHex(s.peek()) {
			s.advance()
		}
		hex := s.src[start:s.off]
		if s.advance() != '}' || hex == "" {
			return `\u{…} needs hex digits and a closing brace`
		}
		n, err := strconv.ParseUint(hex, 16, 32)
		if err != nil || n > unicode.MaxRune || (n >= 0xD800 && n <= 0xDFFF) {
			return fmt.Sprintf(`\u{%s} is not a Unicode scalar value`, hex)
		}
		b.WriteRune(rune(n))
	default:
		return fmt.Sprintf(`unknown escape \%c`, r)
	}
	return ""
}

func isDigit(r rune) bool { return r >= '0' && r <= '9' }

func isHex(r rune) bool { return isDigit(r) || (r|0x20 >= 'a' && r|0x20 <= 'f') }

func isUpperASCII(w string) bool {
	if w == "" {
		return false
	}
	for i := 0; i < len(w); i++ {
		if w[i] < 'A' || w[i] > 'Z' {
			return false
		}
	}
	return true
}

func isVersion(w string) bool {
	if len(w) < 2 || w[0] != 'v' {
		return false
	}
	for i := 1; i < len(w); i++ {
		if !isDigit(rune(w[i])) {
			return false
		}
	}
	return true
}

// durationOrder lists the duration units, largest first (B.3). A unit
// that is a prefix of another comes after it, so the longest one matches.
var durationOrder = []string{"y", "mo", "w", "d", "h", "ms", "m", "s"}

// durationRank is the order the units must appear in: y mo w d h m s ms.
var durationRank = map[string]int{"y": 0, "mo": 1, "w": 2, "d": 3, "h": 4, "m": 5, "s": 6, "ms": 7}

// durationUnits checks what follows the first number of a duration: a
// unit, then optionally more number and unit pairs (2h30m, 1y6mo), each
// unit smaller than the one before. It returns an error message or "".
func durationUnits(rest string) string {
	last := -1
	for rest != "" {
		unit := ""
		for _, u := range durationOrder {
			if strings.HasPrefix(rest, u) {
				unit = u
				break
			}
		}
		if unit == "" {
			return fmt.Sprintf("unknown unit in %q (durations use y, mo, w, d, h, m, s, ms)", rest)
		}
		if durationRank[unit] <= last {
			return fmt.Sprintf("duration units go from largest to smallest, each once: %q", unit)
		}
		last = durationRank[unit]
		rest = rest[len(unit):]
		digits := strings.IndexFunc(rest, func(r rune) bool { return !isDigit(r) })
		switch {
		case rest == "":
		case digits == 0:
			return fmt.Sprintf("unknown unit in %q (durations use y, mo, w, d, h, m, s, ms)", rest)
		case digits < 0:
			return "a duration part needs a unit after its number"
		default:
			rest = rest[digits:]
		}
	}
	return ""
}
