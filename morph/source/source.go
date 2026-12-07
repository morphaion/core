// Package source is the port through which Morph tools read packages by
// module name.
package source

import "errors"

// ErrNotFound is returned by Read for a module that does not exist.
var ErrNotFound = errors.New("package not found")

// PackageSource reads Morph packages by module name (morph.lifecycle).
type PackageSource interface {
	// Read returns the package's file path, for positions in messages,
	// and its source.
	Read(module string) (path string, src []byte, err error)
	// List returns the module names of every package there is.
	List() ([]string, error)
}
