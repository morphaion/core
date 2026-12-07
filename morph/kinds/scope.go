package kinds

import "github.com/morphaion/core/morph/ast"

// Scope is the kinds a file may use: those of the packages it imports.
type Scope interface {
	// At is the kind of that name that may stand at a place of the
	// kernel, or nil.
	At(place ast.PlaceKind, name string) *Kind
	// Inside is every kind that may stand inside an instance of the
	// container: placed in it, and declared by an imported package or by
	// the container's own.
	Inside(container *Kind) []*Kind
	// Placed is every kind in scope that may stand at a place of the
	// kernel.
	Placed(place ast.PlaceKind) []*Kind
	// Imported reports whether the file imports the package.
	Imported(module string) bool
	// Declaring names a package that declares a kind of that name, whether
	// imported or not, for the hint "… is not imported. It is declared by …".
	Declaring(name string) (module string, layer int, ok bool)
}

// Declarer finds the package that declares a kind name, among every
// package there is. The loader implements it.
type Declarer interface {
	Declaring(name string) (module string, layer int, ok bool)
}

type scope struct {
	set       Set
	imported  map[string]bool
	declaring Declarer
}

var _ Scope = (*scope)(nil)

// NewScope returns the scope of a file that imports the given packages,
// over the compiled kinds of those packages and the packages they import.
// declaring may be nil.
func NewScope(set Set, imports []string, declaring Declarer) Scope {
	s := &scope{set: set, imported: map[string]bool{}, declaring: declaring}
	for _, m := range imports {
		s.imported[m] = true
	}
	return s
}

// Empty returns the scope of a file that imports nothing.
func Empty() Scope { return &scope{imported: map[string]bool{}} }

func (s *scope) At(place ast.PlaceKind, name string) *Kind {
	if s.set == nil {
		return nil
	}
	for _, k := range s.set.Named(name) {
		if !s.imported[k.Module] {
			continue
		}
		for _, p := range k.Places {
			if p.At == place {
				return k
			}
		}
	}
	return nil
}

func (s *scope) Inside(container *Kind) []*Kind {
	if s.set == nil {
		return nil
	}
	var out []*Kind
	for k := range s.set.All() {
		if (s.imported[k.Module] || k.Module == container.Module) && placedIn(k, container) {
			out = append(out, k)
		}
	}
	return out
}

func (s *scope) Placed(place ast.PlaceKind) []*Kind {
	if s.set == nil {
		return nil
	}
	var out []*Kind
	for k := range s.set.All() {
		if !s.imported[k.Module] {
			continue
		}
		for _, p := range k.Places {
			if p.At == place {
				out = append(out, k)
				break
			}
		}
	}
	return out
}

func (s *scope) Imported(module string) bool { return s.imported[module] }

// Declaring prefers an imported package that declares the name, so a
// kind that is imported but out of place is never called "not imported".
func (s *scope) Declaring(name string) (string, int, bool) {
	if s.set != nil {
		for _, k := range s.set.Named(name) {
			if s.imported[k.Module] {
				if s.declaring != nil {
					if m, layer, ok := s.declaring.Declaring(name); ok && m == k.Module {
						return m, layer, true
					}
				}
				return k.Module, 0, true
			}
		}
	}
	if s.declaring == nil {
		return "", 0, false
	}
	return s.declaring.Declaring(name)
}
