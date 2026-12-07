package lexer_test

import (
	"os"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/morphaion/core/internal/spectest"
	"github.com/morphaion/core/morph/lexer"
	"github.com/morphaion/core/morph/token"
)

type tok struct {
	kind token.Kind
	text string
}

func lex(src string) []tok {
	var out []tok
	for _, t := range lexer.All("t.morph", []byte(src)) {
		if t.Kind == token.EOF {
			break
		}
		text := t.Text
		if t.Kind == token.String || t.Kind == token.Illegal {
			text = t.Value
		}
		out = append(out, tok{t.Kind, text})
	}
	return out
}

func TestTokens(t *testing.T) {
	cases := []struct {
		src  string
		want []tok
	}{
		{"type Ticket : Request {", []tok{{token.Reserved, "type"}, {token.Name, "Ticket"}, {token.Colon, ":"}, {token.Name, "Request"}, {token.LBrace, "{"}}},
		{"kind clock", []tok{{token.Name, "kind"}, {token.Name, "clock"}}}, // contextual
		{"a.b->c", []tok{{token.Name, "a"}, {token.Dot, "."}, {token.Name, "b"}, {token.Arrow, "->"}, {token.Name, "c"}}},
		{"x != 1 <= 2 >= 3 < > = - + * / | ? %", []tok{{token.Name, "x"}, {token.NotEq, "!="}, {token.Number, "1"}, {token.LtEq, "<="}, {token.Number, "2"}, {token.GtEq, ">="}, {token.Number, "3"}, {token.Lt, "<"}, {token.Gt, ">"}, {token.Eq, "="}, {token.Minus, "-"}, {token.Plus, "+"}, {token.Star, "*"}, {token.Slash, "/"}, {token.Pipe, "|"}, {token.Question, "?"}, {token.PercentSign, "%"}}},
		{"10_000 0.5 5% 0.5%", []tok{{token.Number, "10_000"}, {token.Number, "0.5"}, {token.Percent, "5%"}, {token.Percent, "0.5%"}}},
		{"30s 5m 48h 7d 2w 250ms", []tok{{token.Duration, "30s"}, {token.Duration, "5m"}, {token.Duration, "48h"}, {token.Duration, "7d"}, {token.Duration, "2w"}, {token.Duration, "250ms"}}},
		{"10y 6mo 2h30m 1y6mo 1d12h 1m30s500ms", []tok{{token.Duration, "10y"}, {token.Duration, "6mo"}, {token.Duration, "2h30m"}, {token.Duration, "1y6mo"}, {token.Duration, "1d12h"}, {token.Duration, "1m30s500ms"}}},
		{"10_000 EUR", []tok{{token.Money, "10_000 EUR"}}},
		{"30 ml_min", []tok{{token.Number, "30"}, {token.Name, "ml_min"}}},
		{"100 EURO", []tok{{token.Number, "100"}, {token.Name, "EURO"}}},
		{"v4 v2.1 v2.x vx", []tok{{token.Version, "v4"}, {token.Version, "v2.1"}, {token.Version, "v2"}, {token.Dot, "."}, {token.Name, "x"}, {token.Name, "vx"}}},
		{"REQ-481 A-b", []tok{{token.RequestID, "REQ-481"}, {token.Name, "A"}, {token.Minus, "-"}, {token.Name, "b"}}},
		{"@john_doe", []tok{{token.Mention, "@john_doe"}}},
		{"@arch-lead", []tok{{token.Mention, "@arch-lead"}}},
		{"@p-1042", []tok{{token.Mention, "@p-1042"}}},
		{"@a-b-c", []tok{{token.Mention, "@a-b-c"}}},
		{"@a- b", []tok{{token.Mention, "@a"}, {token.Minus, "-"}, {token.Name, "b"}}},
		{"@a - b", []tok{{token.Mention, "@a"}, {token.Minus, "-"}, {token.Name, "b"}}},
		{"@a--b", []tok{{token.Mention, "@a"}, {token.Minus, "-"}, {token.Minus, "-"}, {token.Name, "b"}}},
		{`"a \"b\"\n\u{1F44D}"`, []tok{{token.String, "a \"b\"\n👍"}}},
		{"a # comment\nb", []tok{{token.Name, "a"}, {token.Name, "b"}}},
		{"_x öğrenci", []tok{{token.Name, "_x"}, {token.Name, "öğrenci"}}},
		{"none true not sum", []tok{{token.Reserved, "none"}, {token.Reserved, "true"}, {token.Reserved, "not"}, {token.Reserved, "sum"}}},
		{"package assert scenario packages", []tok{{token.Reserved, "package"}, {token.Reserved, "assert"}, {token.Reserved, "scenario"}, {token.Name, "packages"}}},
	}
	for _, c := range cases {
		got := lex(c.src)
		if !equal(got, c.want) {
			t.Errorf("%q:\n got  %v\n want %v", c.src, got, c.want)
		}
	}
}

func TestEmojiNames(t *testing.T) {
	cases := []struct {
		src  string
		want []tok
	}{
		{"😢 -> 🙂", []tok{{token.Name, "😢"}, {token.Arrow, "->"}, {token.Name, "🙂"}}},
		{"👍🏽 👍", []tok{{token.Name, "👍🏽"}, {token.Name, "👍"}}},     // skin tone stays in the cluster
		{"👨‍👩‍👧", []tok{{token.Name, "👨‍👩‍👧"}}},                    // joined sequence
		{"🇹🇷 1️⃣", []tok{{token.Name, "🇹🇷"}, {token.Name, "1️⃣"}}}, // flag, keycap
		{"🔥🔥", []tok{{token.Name, "🔥🔥"}}},                          // a run of emoji is one name
		{"a🙂", []tok{{token.Name, "a"}, {token.Name, "🙂"}}},        // never a mix of word and emoji
	}
	for _, c := range cases {
		if got := lex(c.src); !equal(got, c.want) {
			t.Errorf("%q:\n got  %v\n want %v", c.src, got, c.want)
		}
	}
}

func TestErrors(t *testing.T) {
	cases := map[string]string{
		`"open`:      "string is not closed",
		`"\q"`:       "unknown escape",
		`"\u{D800}"`: "not a Unicode scalar value",
		"10x":        `unknown unit in "x"`,
		"30m2h":      "from largest to smallest",
		"1h1h":       "from largest to smallest",
		"2h30":       "needs a unit after its number",
		"1__0":       "'_' in a number",
		"!":          "'!' is only used",
		"@":          "a mention needs a name",
		"~":          "unexpected character",
	}
	for src, want := range cases {
		got := lex(src)
		if len(got) == 0 || got[0].kind != token.Illegal || !strings.Contains(got[0].text, want) {
			t.Errorf("%q: got %v, want an error containing %q", src, got, want)
		}
	}
}

func TestPositions(t *testing.T) {
	toks := lexer.All("f.morph", []byte("a\n  öb c"))
	want := []token.Pos{{File: "f.morph", Offset: 0, Line: 1, Col: 1}, {File: "f.morph", Offset: 4, Line: 2, Col: 3}, {File: "f.morph", Offset: 8, Line: 2, Col: 6}}
	for i, p := range want {
		if toks[i].Pos != p {
			t.Errorf("token %d: got %v, want %v", i, toks[i].Pos, p)
		}
	}
}

// Every file of the specification lexes without an error. A failure is
// either a lexer bug or a finding about the spec.
func TestSpecFiles(t *testing.T) {
	for _, path := range spectest.MorphFiles(t) {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, tk := range lexer.All(path, src) {
			if tk.Kind == token.Illegal {
				t.Errorf("%s: %s", tk.Pos, tk.Value)
			}
		}
	}
}

func FuzzScanner(f *testing.F) {
	for _, s := range []string{"type A { x: Int }", `"a\u{1F44D}"`, "10_000 EUR", "👨‍👩‍👧 1️⃣ 🇹🇷", "v2.1 REQ-1 @a", "#c\n->"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, src string) {
		if !utf8.ValidString(src) {
			return
		}
		toks := lexer.All("fuzz", []byte(src))
		end := 0
		for _, tk := range toks {
			if tk.Pos.Offset < end || tk.Pos.Offset > len(src) {
				t.Fatalf("token %v starts at %d, before %d or past the end", tk, tk.Pos.Offset, end)
			}
			if tk.Kind != token.EOF && tk.Text == "" {
				t.Fatalf("empty token %v", tk)
			}
			end = tk.Pos.Offset + len(tk.Text)
		}
	})
}

func equal(a, b []tok) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
