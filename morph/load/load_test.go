package load_test

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/morphaion/core/internal/spectest"
	"github.com/morphaion/core/morph/ast"
	"github.com/morphaion/core/morph/load"
	"github.com/morphaion/core/morph/parser"
	"github.com/morphaion/core/morph/source"
	"github.com/morphaion/core/morph/source/dir"
)

var update = flag.Bool("update", false, "rewrite the golden files")

// specLoader loads the standard packages of the spec.
func specLoader(t testing.TB) load.Loader {
	t.Helper()
	return load.New(dir.New(filepath.Join(spectest.Dir(t), "packages")))
}

func parseWith(l load.Loader, name, src string) (*ast.File, error) {
	return parser.New(l).Parse(name, []byte(src))
}

// Each testdata/*.morph, written against the standard packages, parses
// without errors to the tree in its .golden.
func TestGolden(t *testing.T) {
	files, _ := filepath.Glob("testdata/*.morph")
	if len(files) == 0 {
		t.Fatal("no testdata")
	}
	l := specLoader(t)
	for _, path := range files {
		t.Run(filepath.Base(path), func(t *testing.T) {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			f, err := parseWith(l, path, string(src))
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
	l := specLoader(t)
	cases := map[string]string{
		"module m\nimport morph.lifecycle\nclock C for A { initially running }":             "'clock' is not imported. It is declared by morph.time (layer 3).",
		"module m\nimport morph.time\nclock C for A { initially running  ticks fast }":      "expected a clause of clock or a kind placed inside it",
		"module m\nimport morph.time\nclock C for A { runs on Opened }":                     "clock needs the clause 'initially'",
		"module m\nimport morph.time\nclock C for A { initially running  in Cal  in Cal }":  "the clause 'in' of clock may appear only once",
		"module m\nimport morph.lifecycle\ntype T { transition -> b }":                      "does not start any header of kind transition",
		"module m\nimport morph.nothing":                                                    "import morph.nothing",
		"module m\nimport morph.enum\ntype T { s: enum { a, b  }\n  stats: enum { 2, 3 } }": "does not start any header of kind enum",
		"module m\nimport morph.time\nrule R on T { calendar Cal { zone \"UTC\" } }":        "kind morph.time.calendar cannot stand among a rule's clauses",
	}
	for src, want := range cases {
		_, err := parseWith(l, "t.morph", src)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q:\n got %v\nwant an error containing %q", src, err, want)
		}
	}
}

// memSource is a PackageSource held in memory, for layers and cycles.
type memSource map[string]string

func (m memSource) Read(module string) (string, []byte, error) {
	src, ok := m[module]
	if !ok {
		return "", nil, source.ErrNotFound
	}
	return module + ".morph", []byte(src), nil
}

func (m memSource) List() ([]string, error) {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out, nil
}

func TestLayersAndCycles(t *testing.T) {
	kind := "kind k%s { header a: Name native x.k v1 }\n"
	cases := []struct {
		name string
		src  memSource
		want string
	}{
		{"layer", memSource{
			"morph.low":  "module morph.low layer 1\nimport morph.high\n" + strings.Replace(kind, "%s", "1", 1),
			"morph.high": "module morph.high layer 2\n" + strings.Replace(kind, "%s", "2", 1),
		}, "morph.low (layer 1) imports morph.high (layer 2)"},
		{"cycle", memSource{
			"morph.a": "module morph.a layer 1\nimport morph.b\n",
			"morph.b": "module morph.b layer 1\nimport morph.a\n",
		}, "import cycle: morph.a -> morph.b -> morph.a"},
		{"module name", memSource{
			"morph.a": "module morph.other layer 1\n",
		}, "does not declare module morph.a"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := parseWith(load.New(c.src), "t.morph", "module m\nimport morph."+map[string]string{"layer": "low", "cycle": "a", "module name": "a"}[c.name])
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("got %v, want an error containing %q", err, c.want)
			}
		})
	}
}

// A user module (not a package) brings no kinds and is no error.
func TestUserModule(t *testing.T) {
	if _, err := parseWith(specLoader(t), "t.morph", "module m\nimport billing\nimport morph.enum\nenum E { a }"); err != nil {
		t.Error(err)
	}
}

// Every standard package loads through its own imports.
func TestSpecPackages(t *testing.T) {
	src := dir.New(filepath.Join(spectest.Dir(t), "packages"))
	modules, err := src.List()
	if err != nil || len(modules) == 0 {
		t.Fatalf("List: %v, %v", modules, err)
	}
	l := load.New(src)
	for _, m := range modules {
		if _, err := l.Package(m); err != nil {
			t.Errorf("%s: %v", m, err)
		}
	}
}

// TestSpecRun parses every Morph file of the spec. A file that fails must
// be listed in testdata/spec-known-failures.txt with the spec issues that
// track it; a listed file that parses must leave the list. -v logs every
// error, for the example-triager agent.
func TestSpecRun(t *testing.T) {
	l := specLoader(t)
	root := spectest.Dir(t)
	known := knownFailures(t, "testdata/spec-known-failures.txt")
	ok, files := 0, spectest.MorphFiles(t)
	for _, path := range files {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			t.Fatal(err)
		}
		rel = filepath.ToSlash(rel)
		issues, listed := known[rel]
		delete(known, rel)
		_, err = parseWith(l, rel, string(src))
		switch {
		case err == nil && listed:
			t.Errorf("%s parses now: remove it from the known failures (%s)", rel, issues)
		case err == nil:
			ok++
			t.Logf("ok   %s", rel)
		case listed:
			t.Logf("FAIL %s (known, %s)", rel, issues)
		default:
			t.Errorf("%s fails and is not a known failure (its errors follow)", rel)
		}
		if err != nil {
			for _, e := range strings.Split(err.Error(), "\n") {
				t.Logf("       %s", e)
			}
		}
	}
	for rel := range known {
		t.Errorf("%s is a known failure but not a spec file", rel)
	}
	t.Logf("spec run: %d of %d files parse", ok, len(files))
}

// knownFailures reads "path issue..." lines; # starts a comment.
func knownFailures(t *testing.T, path string) map[string]string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]string{}
	for _, line := range strings.Split(string(data), "\n") {
		if line = strings.TrimSpace(line); line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		file, issues, found := strings.Cut(line, " ")
		if !found {
			t.Fatalf("%s: %q names no issue", path, line)
		}
		if _, dup := known[file]; dup {
			t.Fatalf("%s: %s is listed twice", path, file)
		}
		known[file] = issues
	}
	return known
}

func FuzzParseWithPackages(f *testing.F) {
	l := specLoader(f)
	for _, path := range []string{"testdata/layer1.morph", "testdata/layer2.morph", "testdata/layer3.morph"} {
		src, err := os.ReadFile(path)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(string(src))
	}
	f.Fuzz(func(t *testing.T, src string) {
		_, _ = parseWith(l, "fuzz", src)
	})
}

// An expression slot ends before what may follow it: the rest of its
// pattern, beyond an optional group.
func TestStopAfterGroup(t *testing.T) {
	src := memSource{"morph.p": "module morph.p layer 1\n" +
		"kind probe { header n: Name ( when c: Expr )? within d: Duration  native x.probe v1 }\n"}
	f, err := parseWith(load.New(src), "t.morph", "module m\nimport morph.p\nprobe A when ok within 2d")
	if err != nil {
		t.Fatal(err)
	}
	if got := ast.Dump(f.Defs[0]); !strings.Contains(got, "Label: d") || !strings.Contains(got, `duration "2d"`) {
		t.Errorf("'within 2d' should be the header's own item:\n%s", got)
	}
}

// Inside braces only the enclosing kind's clauses may follow an
// expression, not those of the kinds around it.
func TestStopsInsideBraces(t *testing.T) {
	src := memSource{"morph.p": "module morph.p layer 1\n" +
		"kind outer { header n: Name  many within d: Duration  native x.o v1 }\n" +
		"kind mid in outer { header n: Name  native x.m v1 }\n" +
		"kind inner in mid { header c: Expr  native x.i v1 }\n"}
	_, err := parseWith(load.New(src), "t.morph", "module m\nimport morph.p\nouter O { mid M { inner x within 2d of y } within 1d }")
	if err != nil {
		t.Errorf("'within 2d of y' is an expression inside mid: %v", err)
	}
}

// A package with errors still brings the kinds that compiled, and its
// compile errors reach every file that imports it.
func TestBrokenPackage(t *testing.T) {
	src := memSource{
		"morph.a": "module morph.a layer 1\nkind ka { header n: Name  native x.a v1 }\ntype {\n",
		"morph.b": "module morph.b layer 1\nkind kb { header n: Name }\n",
	}
	l := load.New(src)
	_, err := parseWith(l, "a.morph", "module m\nimport morph.a\nka X")
	if err == nil || !strings.Contains(err.Error(), "import morph.a") || strings.Contains(err.Error(), "unknown definition") {
		t.Errorf("want the package's error and its kind usable, got %v", err)
	}
	for _, name := range []string{"b1.morph", "b2.morph"} {
		if _, err := parseWith(l, name, "module m\nimport morph.b\nkb X"); err == nil || !strings.Contains(err.Error(), "has no meaning") {
			t.Errorf("%s: want the compile error of morph.b, got %v", name, err)
		}
	}
}
