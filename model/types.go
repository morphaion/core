package model

import (
	"errors"
	"fmt"
)

// Kind says which primitive a type describes.
type Kind string

const (
	KindEntity   Kind = "entity"
	KindRelation Kind = "relation"
	KindEvent    Kind = "event"
)

// TypeDef is the content of a type. Types are entities whose type is
// TypeType; a TypeDef is carried in the "def" payload of TypeDefined and
// TypeRevised events, so every type is versioned. Spec: model 3, meta layer.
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

// AttrType is the value type of an attribute.
type AttrType string

const (
	AttrString AttrType = "string"
	AttrInt    AttrType = "int"
	AttrFloat  AttrType = "float"
	AttrBool   AttrType = "bool"
	AttrTime   AttrType = "time"
	AttrID     AttrType = "id"
)

// AttrDef declares one derived attribute.
type AttrDef struct {
	Name     string
	Type     AttrType
	Required bool
}

// RelationRule says which relation type may connect this type to a target type.
type RelationRule struct {
	Relation ID
	Target   ID
	Min, Max int // cardinality; Max 0 means unbounded
}

// Type definition errors.
var (
	ErrNoTypeID      = errors.New("type has no ID")
	ErrBadKind       = errors.New("type has an unknown kind")
	ErrBadVersion    = errors.New("type version starts at 1")
	ErrDuplicateAttr = errors.New("attribute is declared twice")
	ErrDuplicateLC   = errors.New("lifecycle is declared twice")
)

// Validate checks the definition, its attributes and every lifecycle,
// and returns every problem found.
func (d TypeDef) Validate() error {
	var errs []error
	if d.ID == "" {
		errs = append(errs, ErrNoTypeID)
	}
	switch d.Kind {
	case KindEntity, KindRelation, KindEvent:
	default:
		errs = append(errs, fmt.Errorf("%w: %q", ErrBadKind, d.Kind))
	}
	if d.Version < 1 {
		errs = append(errs, ErrBadVersion)
	}
	attrs := map[string]bool{}
	for _, a := range d.Attributes {
		if attrs[a.Name] {
			errs = append(errs, fmt.Errorf("%w: %s", ErrDuplicateAttr, a.Name))
		}
		attrs[a.Name] = true
	}
	lcs := map[string]bool{}
	for _, l := range d.Lifecycles {
		if lcs[l.Name] {
			errs = append(errs, fmt.Errorf("%w: %q", ErrDuplicateLC, l.Name))
		}
		lcs[l.Name] = true
		if err := l.Validate(); err != nil {
			errs = append(errs, fmt.Errorf("lifecycle %q: %w", l.Name, err))
		}
	}
	return errors.Join(errs...)
}
