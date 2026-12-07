// Package spectest finds the specification repository for tests that run
// over its packages and examples. It is ../spec next to the module, or the
// directory in MORPH_SPEC. In CI (CI set) a missing spec fails the test;
// elsewhere it skips it.
package spectest

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
)

// Dir returns the specification directory.
func Dir(t testing.TB) string {
	t.Helper()
	dir := os.Getenv("MORPH_SPEC")
	if dir == "" {
		_, file, _, _ := runtime.Caller(0)
		dir = filepath.Join(filepath.Dir(file), "..", "..", "..", "spec")
	}
	if _, err := os.Stat(filepath.Join(dir, "docs", "grammar.ebnf")); err != nil {
		if os.Getenv("CI") != "" {
			t.Fatalf("specification not found at %s (set MORPH_SPEC): %v", dir, err)
		}
		t.Skipf("specification not found at %s (set MORPH_SPEC)", dir)
	}
	return dir
}

// MorphFiles returns every .morph file under the specification's packages
// and examples, sorted.
func MorphFiles(t testing.TB) []string {
	t.Helper()
	root := Dir(t)
	var files []string
	for _, sub := range []string{"packages", "examples"} {
		err := filepath.WalkDir(filepath.Join(root, sub), func(path string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && filepath.Ext(path) == ".morph" {
				files = append(files, path)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	sort.Strings(files)
	return files
}
