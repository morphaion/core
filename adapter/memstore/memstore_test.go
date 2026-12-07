package memstore_test

import (
	"testing"

	"github.com/morphaion/core/adapter/memstore"
	"github.com/morphaion/core/port"
	"github.com/morphaion/core/port/porttest"
)

// The in-memory store meets the EventStore contract; its behaviour is
// specified there, not here.
func TestContract(t *testing.T) {
	porttest.EventStore(t, func(*testing.T) port.EventStore { return memstore.New() })
}
