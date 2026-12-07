package lexer

import "unicode"

// isXIDStart approximates the Unicode property XID_Start (UAX #31) from
// the tables in the standard library: letters, letter numbers and
// Other_ID_Start. The NFKC adjustments that make XID differ from ID
// touch a handful of rare code points.
func isXIDStart(r rune) bool {
	if r < 0x80 {
		return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
	}
	return unicode.IsLetter(r) || unicode.Is(unicode.Nl, r) || unicode.Is(unicode.Other_ID_Start, r)
}

// isXIDContinue approximates XID_Continue: XID_Start plus nonspacing and
// spacing marks, decimal digits, connector punctuation and
// Other_ID_Continue.
func isXIDContinue(r rune) bool {
	if r < 0x80 {
		return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_'
	}
	return isXIDStart(r) ||
		unicode.In(r, unicode.Mn, unicode.Mc, unicode.Nd, unicode.Pc, unicode.Other_ID_Continue)
}
