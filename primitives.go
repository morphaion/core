// Package core holds Morphaion's three primitives (Entity, Relation, Event),
// the type system built on them, and the ports the core talks through.
package core

import (
	"errors"
	"time"
)

// ID identifies any entity, relation, event or type.
type ID string

// Entity is an identity with a type. Its attributes are not stored here:
// they are derived from the events that target it.
type Entity struct {
	ID   ID
	Type ID
}

// Relation is a typed, directed link. It is created and ended by events,
// so it always has a validity interval.
type Relation struct {
	ID     ID
	Type   ID
	Source ID
	Target ID
}

// Event is the only immutable record in the system.
type Event struct {
	ID         ID
	Type       ID
	Actor      ID             // exactly one actor (axiom 1)
	Targets    []ID           // entities or relations the event affects
	Payload    map[string]any // event-specific data
	ValidAt    time.Time      // when it is true in the world
	RecordedAt time.Time      // when the system learned it
	Causes     []ID           // events that led to this one (axiom 3)
	Group      *ID            // atomic change set (axiom 4)
}

// Well-known IDs for the bootstrap seed.
const (
	TypeType  ID = "type"  // the type of all types, including itself
	TypeActor ID = "actor" // the type of actors
	System    ID = "system"
)

// Core event types understood by the state fold.
const (
	EntityCreated   ID = "entity.created"
	AttributeSet    ID = "attribute.set"
	RelationCreated ID = "relation.created"
	RelationEnded   ID = "relation.ended"
	Transitioned    ID = "lifecycle.transitioned" // a transition completed
	Started         ID = "lifecycle.started"      // a durable transition started
	Aborted         ID = "lifecycle.aborted"      // a durable transition aborted
	TypeDefined     ID = "type.defined"
	TypeRevised     ID = "type.revised"
)

// Validation errors.
var (
	ErrNoID     = errors.New("event has no ID")
	ErrNoType   = errors.New("event has no type")
	ErrNoActor  = errors.New("event has no actor")
	ErrNoValid  = errors.New("event has no valid time")
	ErrNoRecord = errors.New("event has no recorded time")
)

// Validate checks the axioms every single event must satisfy.
func (e Event) Validate() error {
	switch {
	case e.ID == "":
		return ErrNoID
	case e.Type == "":
		return ErrNoType
	case e.Actor == "":
		return ErrNoActor
	case e.ValidAt.IsZero():
		return ErrNoValid
	case e.RecordedAt.IsZero():
		return ErrNoRecord
	}
	return nil
}
