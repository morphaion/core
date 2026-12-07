// Package keyword names the words with a fixed role in the kernel grammar
// of Morph: the reserved words of B.6 and the kernel's contextual
// keywords. Keywords of kinds are not here: they come from the patterns
// of the packages, as data.
package keyword

// Word is a keyword as written.
type Word string

// Reserved words (B.6). They start a kernel definition or have a fixed
// meaning in every expression, so they are never names.
const (
	Module Word = "module"
	Import Word = "import"
	Type   Word = "type"
	Extend Word = "extend"
	Event  Word = "event"
	Relate Word = "relate"
	Rule   Word = "rule"
	Derive Word = "derive"
	Sum    Word = "sum"
	Count  Word = "count"
	Min    Word = "min"
	Max    Word = "max"
	Avg    Word = "avg"
	And    Word = "and"
	Or     Word = "or"
	Not    Word = "not"
	Self   Word = "self"
	None   Word = "none"
	True   Word = "true"
	False  Word = "false"
)

// Contextual keywords of the kernel: keywords only where the grammar
// expects them, ordinary names anywhere else.
const (
	Morph    Word = "morph"
	Layer    Word = "layer"
	Owner    Word = "owner"
	As       Word = "as"
	Renamed  Word = "renamed"
	Merged   Word = "merged"
	Split    Word = "split"
	From     Word = "from"
	Where    Word = "where"
	Internal Word = "internal"
	Kind     Word = "kind"
	Agent    Word = "agent"
	Role     Word = "role"
	Open     Word = "open"
	Set      Word = "set"
	List     Word = "list"
	Of       Word = "of"
	On       Word = "on"
	In       Word = "in"
	When     Word = "when"
	Require  Word = "require"
	Because  Word = "because"
	Within   Word = "within"
	For      Word = "for"
	Over     Word = "over"
	Last     Word = "last"
	Distinct Word = "distinct"
	Field    Word = "field"
	Header   Word = "header"
	Once     Word = "once"
	Optional Word = "optional"
	Many     Word = "many"
	Body     Word = "body"
	Inline   Word = "inline"
	Bare     Word = "bare"
	Native   Word = "native"
	Means    Word = "means"
)

var reserved = map[string]bool{}

func init() {
	for _, w := range []Word{
		Module, Import, Type, Extend, Event, Relate, Rule, Derive,
		Sum, Count, Min, Max, Avg, And, Or, Not, Self, None, True, False,
	} {
		reserved[string(w)] = true
	}
}

// IsReserved reports whether a word is reserved (B.6).
func IsReserved(word string) bool { return reserved[word] }

// IsAggregate reports whether a word names an aggregate.
func IsAggregate(word string) bool {
	switch Word(word) {
	case Sum, Count, Min, Max, Avg:
		return true
	}
	return false
}
