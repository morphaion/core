package dir_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/morphaion/core/morph/source"
	"github.com/morphaion/core/morph/source/dir"
)

func TestDir(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"morph.b.morph", "morph.a.morph", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("module x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	src := dir.New(root)

	path, body, err := src.Read("morph.a")
	if err != nil || filepath.Base(path) != "morph.a.morph" || string(body) != "module x" {
		t.Errorf("Read(morph.a) = %q, %q, %v", path, body, err)
	}
	for _, m := range []string{"morph.c", "", "../morph.a", `a\b`} {
		if _, _, err := src.Read(m); !errors.Is(err, source.ErrNotFound) {
			t.Errorf("Read(%q): want ErrNotFound, got %v", m, err)
		}
	}
	if got, err := src.List(); err != nil || !slices.Equal(got, []string{"morph.a", "morph.b"}) {
		t.Errorf("List() = %v, %v", got, err)
	}
}
