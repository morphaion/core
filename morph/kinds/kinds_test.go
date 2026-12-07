package kinds_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/morphaion/core/internal/spectest"
	"github.com/morphaion/core/morph/ast"
	"github.com/morphaion/core/morph/kinds"
	"github.com/morphaion/core/morph/parser"
)

func parse(t *testing.T, name, src string) *ast.File {
	t.Helper()
	f, err := parser.New(parser.NoKinds{}).Parse(name, []byte(src))
	if err != nil {
		t.Fatalf("parse %s: %v", name, err)
	}
	return f
}

// packages parses the standard packages of the spec.
func packages(t *testing.T) []*ast.File {
	t.Helper()
	var files []*ast.File
	for _, path := range spectest.MorphFiles(t) {
		if !strings.Contains(path, string(filepath.Separator)+"packages"+string(filepath.Separator)) {
			continue
		}
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, parse(t, path, string(src)))
	}
	return files
}

func TestSpecPackages(t *testing.T) {
	set, err := kinds.Compile(packages(t)...)
	if err != nil {
		t.Fatalf("the standard packages do not compile:\n%v", err)
	}
	n := 0
	for range set.All() {
		n++
	}
	if n < 50 {
		t.Errorf("compiled %d kinds, want the standard packages' kinds", n)
	}
	step, ok := set.Lookup("step")
	if !ok || step.FullName() != "morph.process.step" || !step.Inline {
		t.Errorf("Lookup(step) = %+v, %v", step, ok)
	}
	if !set.At(ast.PlaceModule, "process") || set.At(ast.PlaceModule, "step") || !set.At(ast.PlaceType, "lifecycle") {
		t.Error("places of process, step or lifecycle are wrong")
	}
	req, _ := set.Lookup("requirement")
	if req == nil || len(req.Clauses) != 3 || !req.Clauses[0].Kernel {
		t.Errorf("requirement should take the rule's three clauses, got %+v", req)
	}
	does, _ := set.Lookup("does")
	if does == nil || does.Places[0].In == nil || does.Places[0].In.FullName() != "morph.lifecycle.transition" {
		t.Errorf("does should be placed in morph.lifecycle.transition, got %+v", does)
	}
}

func TestErrors(t *testing.T) {
	cases := map[string]string{
		// The first draft of morph.process: a branch of first and a
		// nested wait both start with 'wait' and an event name.
		`kind first { many wait awaited: QName match key: Path "->" branch: Block  native p.first v1 }
		 kind wait in first { header awaited: QName match key: Path  native p.wait v1 }`: `inside kind first: clause 'wait' and kind m.wait are not told apart`,
		`kind k { header a: Name "->" b: Name  header a: Name "->" c: Path  native p.k v1 }`:       `kind k: header 1 and header 2 are not told apart`,
		`kind k { header all  header all of x: Name  native p.k v1 }`:                              `kind k: header 1 and header 2`,
		`kind k { header from: Path "=" v: Expr  header from: Name "->" to: Name  native p.k v1 }`: ``,
		`kind k { header previous  header state: Name  native p.k v1 }`:                            ``,
		`kind k { header x: Name }`:                                          `kind k has no meaning`,
		`kind k { header x: Name  native p.k v1  means { } }`:                `more than one meaning`,
		`kind k in type { bare  header x: Name  native p.k v1 }`:             `bare kind k has no place of its own`,
		`kind k { bare  native p.k v1 }`:                                     `bare kind k needs a header`,
		`kind k in nowhere { native p.k v1 }`:                                `unknown kind "nowhere"`,
		`kind k : nothing { native p.k v1 }`:                                 `unknown kind "nothing"`,
		`kind k : rule { header n: Name  once when x: Expr  native p.k v1 }`: `clause 'when' and the rule clause 'when'`,
		`kind when in rule { header x: Expr  native p.k v1 }`:                `among a rule's clauses: the rule clause 'when' and kind m.when`,
		`kind a : b { native p.a v1 }
		 kind b : a { native p.b v1 }`: `takes its own clauses through its base`,
		`kind k { header x: Name  native p.k v1 }
		 kind k { header y: Name  native p.k v1 }`: `declared twice`,
		`kind k { many by who: list of Actor  many by what: Expr  native p.k v1 }`:     `clause 'by' and clause 'by'`,
		`kind k { many by who: list of Actor  many before what: Expr  native p.k v1 }`: ``,
	}
	for src, want := range cases {
		f := parse(t, "m.morph", "module m layer 1\n"+src)
		_, err := kinds.Compile(f)
		switch {
		case want == "" && err != nil:
			t.Errorf("%s\nunexpected error: %v", src, err)
		case want != "" && (err == nil || !strings.Contains(err.Error(), want)):
			t.Errorf("%s\nerror %v, want it to contain %q", src, err, want)
		}
	}
}
