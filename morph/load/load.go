// Package load reads Morph packages by import and gives a file the kinds
// it may use. It is the parser's Resolver: a package is parsed with the
// scope of its own imports, so a package may write instances of a lower
// package's kinds.
package load

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/morphaion/core/morph/ast"
	"github.com/morphaion/core/morph/kinds"
	"github.com/morphaion/core/morph/parser"
	"github.com/morphaion/core/morph/source"
)

// StandardPrefix starts the name of every standard package. An import
// under it that does not exist is an error; any other import that is not
// a package is a user module, which brings no kinds.
const StandardPrefix = "morph."

// Loader loads packages and resolves a file's imports to a scope.
type Loader interface {
	parser.Resolver
	// Package returns a loaded package's file, loading it if needed.
	Package(module string) (*ast.File, error)
}

// pkg is a package as loaded: its file, its layer, the modules it
// imports, and the error that kept it from loading.
type pkg struct {
	file    *ast.File
	layer   int
	imports []string
	err     error
}

type loader struct {
	src      source.PackageSource
	parse    parser.Parser
	packages map[string]*pkg
	loading  []string // the import chain being loaded, for cycles
	sets     map[string]compiled
	index    map[string]declared // kind name to its package, built on demand
}

// compiled is the kinds of one set of packages, with the errors found
// compiling them, so every importer sees them.
type compiled struct {
	set kinds.Set
	err error
}

type declared struct {
	module string
	layer  int
}

var (
	_ Loader         = (*loader)(nil)
	_ kinds.Declarer = (*loader)(nil)
)

// New returns a Loader over src. It is not safe for concurrent use.
func New(src source.PackageSource) Loader {
	l := &loader{src: src, packages: map[string]*pkg{}, sets: map[string]compiled{}}
	l.parse = parser.New(l)
	return l
}

// Scope loads every imported package with its own imports, compiles the
// kinds of all of them, and returns the scope of the importing file. The
// kinds of packages that loaded stay usable when another did not.
func (l *loader) Scope(imports []*ast.Import) (kinds.Scope, error) {
	var errs []error
	var direct []string
	closure := map[string]*pkg{}
	for _, im := range imports {
		module := im.Path.String()
		p, err := l.load(module)
		if errors.Is(err, source.ErrNotFound) && !strings.HasPrefix(module, StandardPrefix) {
			// A user module, not a package: it brings no kinds. Resolving
			// its names is later work (name resolution beyond kinds).
			continue
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("import %s: %w", module, err))
		}
		if p == nil || p.file == nil {
			continue
		}
		// A package with errors still brings the kinds that compiled, so a
		// file that uses them is not flooded with "unknown definition".
		direct = append(direct, module)
		l.collect(module, closure)
	}
	set, err := l.compile(closure)
	if err != nil {
		errs = append(errs, err)
	}
	return kinds.NewScope(set, direct, l), errors.Join(errs...)
}

func (l *loader) Package(module string) (*ast.File, error) {
	p, err := l.load(module)
	if p == nil {
		return nil, err
	}
	return p.file, err
}

// load parses a package once, with the scope of its imports, and checks
// the layer rule (language 2.1): a package imports only packages of its
// own layer or a lower one.
func (l *loader) load(module string) (*pkg, error) {
	if i := slices.Index(l.loading, module); i >= 0 {
		cycle := append(slices.Clone(l.loading[i:]), module)
		return nil, fmt.Errorf("import cycle: %s", strings.Join(cycle, " -> "))
	}
	if p, ok := l.packages[module]; ok {
		return p, p.err
	}
	path, src, err := l.src.Read(module)
	if err != nil {
		return nil, err
	}
	l.loading = append(l.loading, module)
	f, err := l.parse.Parse(path, src)
	l.loading = l.loading[:len(l.loading)-1]

	p := &pkg{file: f, err: err}
	if f.Module != nil {
		p.layer = f.Module.Layer
	}
	if f.Module == nil || f.Module.Name.String() != module {
		p.err = errors.Join(p.err, fmt.Errorf("%s: the file does not declare module %s", path, module))
	}
	for _, im := range f.Imports {
		dep := im.Path.String()
		p.imports = append(p.imports, dep)
		if d, ok := l.packages[dep]; ok && d.layer > p.layer {
			p.err = errors.Join(p.err, fmt.Errorf("%s: %s (layer %d) imports %s (layer %d); a package imports only its own layer or a lower one",
				im.At, module, p.layer, dep, d.layer))
		}
	}
	l.packages[module] = p
	return p, p.err
}

// collect adds a package and everything it imports.
func (l *loader) collect(module string, into map[string]*pkg) {
	p, ok := l.packages[module]
	if !ok || into[module] != nil {
		return
	}
	into[module] = p
	for _, dep := range p.imports {
		l.collect(dep, into)
	}
}

// compile compiles the kinds of a set of packages, once per set.
func (l *loader) compile(closure map[string]*pkg) (kinds.Set, error) {
	modules := make([]string, 0, len(closure))
	for m := range closure {
		modules = append(modules, m)
	}
	slices.Sort(modules)
	key := strings.Join(modules, ",")
	if c, ok := l.sets[key]; ok {
		return c.set, c.err
	}
	files := make([]*ast.File, len(modules))
	for i, m := range modules {
		files[i] = closure[m].file
	}
	set, err := kinds.Compile(files...)
	l.sets[key] = compiled{set: set, err: err}
	return set, err
}

// Declaring finds the package that declares a kind name, among every
// package the source lists. The index is built on the first call, from
// the packages' kind declarations alone, which parse with the kernel.
func (l *loader) Declaring(name string) (string, int, bool) {
	if l.index == nil {
		l.index = map[string]declared{}
		modules, _ := l.src.List()
		kernel := parser.New(parser.NoKinds{})
		for _, m := range modules {
			path, src, err := l.src.Read(m)
			if err != nil {
				continue
			}
			f, _ := kernel.Parse(path, src)
			layer := 0
			if f.Module != nil {
				layer = f.Module.Layer
			}
			for _, d := range f.Defs {
				if kd, ok := d.(*ast.KindDef); ok {
					if _, seen := l.index[kd.Name.Name.Name]; !seen {
						l.index[kd.Name.Name.Name] = declared{module: m, layer: layer}
					}
				}
			}
		}
	}
	d, ok := l.index[name]
	return d.module, d.layer, ok
}
