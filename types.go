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
	Lifecycles []Lifecycle // independent lifecycles; see lifecycle.go
	EventTypes []ID        // event types allowed on instances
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
