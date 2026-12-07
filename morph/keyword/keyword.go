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
	Exists Word = "exists"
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

// Words reserved for future use (B.6): they have no meaning yet, and are
// never names, so a later kernel can use them without breaking a model.
const (
	Package    Word = "package"    // package versions and sources
	Use        Word = "use"        // package versions and sources
	Export     Word = "export"     // package versions and sources
	Public     Word = "public"     // visibility beyond internal
	Private    Word = "private"    // visibility beyond internal
	Let        Word = "let"        // local names in rules and derivations
	Assert     Word = "assert"     // tests and competency questions in a model
	Scenario   Word = "scenario"   // hypothetical overlays for what-if questions
	Fact       Word = "fact"       // axioms of the model, checked like rules
	Implies    Word = "implies"    // logical operator
	Xor        Word = "xor"        // logical operator
	Unknown    Word = "unknown"    // the third truth value
	Always     Word = "always"     // temporal operator
	Eventually Word = "eventually" // temporal operator
)

var reserved, future = map[string]bool{}, map[string]bool{}

func init() {
	for _, w := range []Word{
		Module, Import, Type, Extend, Event, Relate, Rule, Derive,
		Sum, Count, Min, Max, Avg, Exists, And, Or, Not, Self, None, True, False,
	} {
		reserved[string(w)] = true
	}
	for _, w := range []Word{
		Package, Use, Export, Public, Private, Let, Assert, Scenario,
		Fact, Implies, Xor, Unknown, Always, Eventually,
	} {
		reserved[string(w)] = true
		future[string(w)] = true
	}
}

// IsReserved reports whether a word is reserved (B.6), now or for future use.
func IsReserved(word string) bool { return reserved[word] }

// IsFuture reports whether a word is reserved for future use only.
func IsFuture(word string) bool { return future[word] }

// IsAggregate reports whether a word names an aggregate; exists is one
// whose value is true or false.
func IsAggregate(word string) bool {
	switch Word(word) {
	case Sum, Count, Min, Max, Avg, Exists:
		return true
	}
	return false
}
