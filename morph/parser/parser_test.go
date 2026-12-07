package parser_test

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/morphaion/core/internal/spectest"
	"github.com/morphaion/core/morph/ast"
	"github.com/morphaion/core/morph/parser"
)

var update = flag.Bool("update", false, "rewrite the golden files")

func parse(t *testing.T, src string) (*ast.File, error) {
	t.Helper()
	return parser.New(parser.NoKinds{}).Parse("t.morph", []byte(src))
}

// Each testdata/*.morph parses without errors to the tree in its .golden.
func TestGolden(t *testing.T) {
	files, _ := filepath.Glob("testdata/*.morph")
	if len(files) == 0 {
		t.Fatal("no testdata")
	}
	for _, path := range files {
		t.Run(filepath.Base(path), func(t *testing.T) {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			f, err := parser.New(parser.NoKinds{}).Parse(path, src)
			if err != nil {
				t.Fatal(err)
			}
			got := ast.Dump(f)
			golden := strings.TrimSuffix(path, ".morph") + ".golden"
			if *update {
				if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatal(err)
			}
			if got != string(want) {
				t.Errorf("tree differs from %s (run with -update after checking):\n%s", golden, got)
			}
		})
	}
}

func TestErrors(t *testing.T) {
	cases := map[string]string{
		"type A {\n  x Int\n}":                     "expected a field",
		"type A { x: Int":                          "expected }",
		"rule R on A { require }":                  "expected an expression",
		"clock C for A { }":                        `unknown definition "clock"`,
		"kind k { header ( a: Name ) }":            "a group ends with ?, * or +",
		"kind k { native x }":                      "expected version",
		"module m layer 0":                         "a layer is a whole number from 1",
		"type A renamed from B merged from [C] {}": "expected",
		"derive d() { x }":                         "expected name",
		"rule R on A { when x within 2d }":         `expected "of"`,
		"type package { }":                         `"package" is reserved for future use`,
		"type A { scenario: Text }":                `"scenario" is reserved for future use`,
	}
	for src, want := range cases {
		_, err := parse(t, src)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got %v, want an error containing %q", src, err, want)
		}
	}
}

// After an error the parser goes on with the next definition, so a file
// reports all its errors.
func TestRecovery(t *testing.T) {
	src := "type A {\n  x Int\n}\n\nrule R on A {\n  require\n}\n\nevent E { a: Int }\n"
	f, err := parse(t, src)
	if n := strings.Count(err.Error(), "\n") + 1; n != 2 {
		t.Errorf("want 2 errors, got %d: %v", n, err)
	}
	if len(f.Defs) != 1 {
		t.Errorf("the event after the errors is still read: got %d definitions", len(f.Defs))
	}
}

// Every standard package parses with the kernel alone: packages declare
// kinds, they do not use them.
func TestSpecPackages(t *testing.T) {
	for _, path := range spectest.MorphFiles(t) {
		if !strings.Contains(path, string(filepath.Separator)+"packages"+string(filepath.Separator)) {
			continue
		}
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := parser.New(parser.NoKinds{}).Parse(path, src); err != nil {
			t.Errorf("%v", err)
		}
	}
}

func FuzzParse(f *testing.F) {
	for _, s := range []string{
		"module m layer 1 owner role(Maintainer)\nimport a.b as c\ntype T : U { x: set of V }",
		"rule R on T { when a.b != none and not c in d require sum(x.v for x in xs where x.ok over last 30d) <= 2% of total within 2d in Cal of start because \"r\" }",
		"kind k \"doc\" in type, rule header { header a: Name ( \"->\" b: list of Name )+ many c d: x | y native m.k v1 }",
		"derive d(a: T, b) { f(a, distinct from b.c) }",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, src string) {
		_, _ = parser.New(parser.NoKinds{}).Parse("fuzz", []byte(src))
	})
}
