package lexer

import (
	"unicode"

	"github.com/morphaion/core/morph/token"
)

// Code points that stay inside an emoji cluster (UAX #29): the zero-width
// joiner, variation selectors, skin-tone modifiers, the combining keycap
// and tag characters (subdivision flags).
const (
	zwj           = 0x200D
	keycap        = 0x20E3
	vs16          = 0xFE0F
	regionalFirst = 0x1F1E6
	regionalLast  = 0x1F1FF
)

func isRegional(r rune) bool { return r >= regionalFirst && r <= regionalLast }

func isEmojiExtend(r rune) bool {
	return r == 0xFE0E || r == vs16 || r == keycap ||
		(r >= 0x1F3FB && r <= 0x1F3FF) || // skin tones
		(r >= 0xE0020 && r <= 0xE007F) // tags
}

func isPictographic(r rune) bool {
	// ASCII has no pictographs; © and ® are pictographic but are not used
	// as emoji in names unless followed by VS16, which emojiAt handles.
	return r >= 0x80 && unicode.Is(extendedPictographic, r)
}

// keycapAt reports whether a keycap sequence (1️⃣, #️⃣) starts at off.
func (s *scanner) keycapAt(off int) bool {
	r, w := s.peekAt(off)
	if !isDigit(r) && r != '#' && r != '*' {
		return false
	}
	next, w2 := s.peekAt(off + w)
	if next == vs16 {
		next, _ = s.peekAt(off + w + w2)
	}
	return next == keycap
}

// emojiAt reports whether an emoji cluster starts at off.
func (s *scanner) emojiAt(off int) bool {
	r, w := s.peekAt(off)
	if isRegional(r) {
		next, _ := s.peekAt(off + w)
		return isRegional(next)
	}
	return isPictographic(r) || s.keycapAt(off)
}

// emojiRun reads one or more emoji clusters as one name (B.2).
func (s *scanner) emojiRun() (token.Kind, string) {
	for s.emojiAt(s.off) {
		s.emojiCluster()
	}
	return token.Name, ""
}

func (s *scanner) emojiCluster() {
	r := s.advance()
	if isRegional(r) {
		s.advance()
		return
	}
	for {
		next := s.peek()
		switch {
		case isEmojiExtend(next):
			s.advance()
		case next == zwj:
			after, _ := s.peekAt(s.off + 3) // the joiner is three bytes
			if !isPictographic(after) {
				return
			}
			s.advance()
			s.advance()
		default:
			return
		}
	}
}
