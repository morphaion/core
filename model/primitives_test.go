package model

import (
	"errors"
	"testing"
	"time"
)

func validEvent() Event {
	d := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	return Event{ID: "e1", Type: EntityCreated, Actor: System, Targets: []ID{"x"}, ValidAt: d, RecordedAt: d, Epoch: FirstEpoch}
}

func TestTypeDefValidate(t *testing.T) {
	d := TypeDef{ID: "t", Kind: "thing", Version: 0,
		Attributes: []AttrDef{{Name: "a"}, {Name: "a"}},
		Lifecycles: []Lifecycle{{States: States("a")}, {}},
	}
	err := d.Validate()
	for _, want := range []error{ErrBadKind, ErrBadVersion, ErrDuplicateAttr, ErrNoStates} {
		if !errors.Is(err, want) {
			t.Errorf("want %v in %v", want, err)
		}
	}
}

func TestEventValidate(t *testing.T) {
	e := validEvent()
	cases := map[error]func(*Event){
		ErrNoActor:   func(e *Event) { e.Actor = "" },
		ErrNoEpoch:   func(e *Event) { e.Epoch = 0 },
		ErrSelfCause: func(e *Event) { e.Causes = []ID{e.ID} },
	}
	for want, change := range cases {
		bad := e
		change(&bad)
		if err := bad.Validate(); !errors.Is(err, want) {
			t.Errorf("got %v, want %v", err, want)
		}
	}
}
