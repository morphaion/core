// Package porttest holds the contract test suites of the driven ports. Every
// adapter of a port runs its suite, so all adapters are held to one contract
// and not only to their own tests:
//
//	func TestContract(t *testing.T) {
//		porttest.EventStore(t, func(t *testing.T) port.EventStore { return memstore.New() })
//	}
//
// A suite is a table of checks. Each check gets a fresh adapter and returns
// an error instead of failing the test itself, so the suite can be proven to
// catch the faults it is written for (porttest_test.go).
package porttest

import (
	"context"
	"testing"
)

// Check is one clause of a port's contract, run against a fresh adapter.
type Check[P any] struct {
	Name string
	Run  func(ctx context.Context, p P) error
}

// run runs every check as a subtest on a fresh adapter from newP.
func run[P any](t *testing.T, checks []Check[P], newP func(*testing.T) P) {
	t.Helper()
	for _, c := range checks {
		t.Run(c.Name, func(t *testing.T) {
			if err := c.Run(t.Context(), newP(t)); err != nil {
				t.Error(err)
			}
		})
	}
}
