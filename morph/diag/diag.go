// Package diag holds the errors that Morph tools report at a position in
// a source file.
package diag

import (
	"errors"
	"fmt"

	"github.com/morphaion/core/morph/token"
)

// Error is an error at a position.
type Error struct {
	Pos token.Pos
	Msg string
}

func (e *Error) Error() string { return e.Pos.String() + ": " + e.Msg }

// List collects errors, up to Max when Max is above zero, so that a file
// that is not Morph does not flood the output.
type List struct {
	Max  int
	errs []error
}

// Add records an error at pos.
func (l *List) Add(pos token.Pos, format string, args ...any) {
	if l.Max > 0 && len(l.errs) >= l.Max {
		return
	}
	l.errs = append(l.errs, &Error{Pos: pos, Msg: fmt.Sprintf(format, args...)})
}

// Len is the number of errors recorded.
func (l *List) Len() int { return len(l.errs) }

// Err returns every error joined, or nil.
func (l *List) Err() error { return errors.Join(l.errs...) }
