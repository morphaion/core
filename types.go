package core

// Kind says which primitive a type describes.
type Kind string

const (
	KindEntity   Kind = "entity"
	KindRelation Kind = "relation"
	KindEvent    Kind = "event"
)

// TypeDef is the content of a type. Types are entities whose type is
// TypeType; a TypeDef is carried in the payload of TypeDefined and
// TypeRevised events, so every type is versioned.
type TypeDef struct {
	ID         ID
	Name       string
	Kind       Kind
	Version    int
	Parent     ID // optional specialization, e.g. "rule" specializes "knowledge"
	Attributes []AttrDef
	Relations  []RelationRule
	Lifecycle  *Lifecycle
	EventTypes []ID // event types allowed on instances
}

// AttrDef declares one derived attribute.
type AttrDef struct {
	Name     string
	Type     string // "string", "int", "float", "bool", "time", "id"
	Required bool
}

// RelationRule says which relation type may connect this type to a target type.
type RelationRule struct {
	Relation ID
	Target   ID
	Min, Max int // cardinality; Max 0 means unbounded
}

// Lifecycle is part of a type: allowed states and guarded transitions.
type Lifecycle struct {
	Initial     string
	States      []string
	Transitions []Transition
}

// Transition is an event type that moves an instance between states.
type Transition struct {
	From   string
	To     string
	Event  ID
	Guards []ID // requirement IDs that must be satisfied (axiom 7)
	Roles  []ID // roles allowed to perform it (axiom 8)
}

// Allows reports whether a transition from one state to another exists.
func (l *Lifecycle) Allows(from, to string) (Transition, bool) {
	if l == nil {
		return Transition{}, false
	}
	for _, t := range l.Transitions {
		if (t.From == from || t.From == "*") && t.To == to {
			return t, true
		}
	}
	return Transition{}, false
}
