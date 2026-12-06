package core

import "errors"

// ErrDuplicate is returned when an event ID already exists. Events are
// immutable: a correction is a new event, never a rewrite.
var ErrDuplicate = errors.New("event ID already exists")
