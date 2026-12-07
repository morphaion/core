// Package dir is a PackageSource over a directory of <module>.morph files,
// such as the spec's packages/.
package dir

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/morphaion/core/morph/source"
)

type dir struct{ root string }

var _ source.PackageSource = (*dir)(nil)

// New returns a PackageSource that reads root/<module>.morph.
func New(root string) source.PackageSource { return &dir{root: root} }

func (d *dir) Read(module string) (string, []byte, error) {
	if module == "" || strings.ContainsAny(module, `/\`) {
		return "", nil, fmt.Errorf("%q: %w", module, source.ErrNotFound)
	}
	path := filepath.Join(d.root, module+".morph")
	src, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return path, nil, fmt.Errorf("%s: %w", module, source.ErrNotFound)
	}
	return path, src, err
}

func (d *dir) List() ([]string, error) {
	paths, err := filepath.Glob(filepath.Join(d.root, "*.morph"))
	if err != nil {
		return nil, err
	}
	modules := make([]string, len(paths))
	for i, p := range paths {
		modules[i] = strings.TrimSuffix(filepath.Base(p), ".morph")
	}
	sort.Strings(modules)
	return modules, nil
}
