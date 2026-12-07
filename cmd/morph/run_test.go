package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/morphaion/core/internal/spectest"
)

func TestRun(t *testing.T) {
	packages := filepath.Join(spectest.Dir(t), "packages")
	tmp := t.TempDir()
	good := filepath.Join(tmp, "good.morph")
	bad := filepath.Join(tmp, "bad.morph")
	write(t, good, "module m\nimport morph.lifecycle\ntype T { lifecycle open, done }\n")
	write(t, bad, "module m\nclock C { initially stopped }\n")

	cases := []struct {
		args      []string
		code      int
		out, errs string
	}{
		{[]string{}, 2, "", "usage"},
		{[]string{"check", good}, 2, "", "usage"},
		{[]string{"parse", "-packages", packages}, 2, "", "usage"},
		{[]string{"parse", "-packages", packages, good}, 0, "", ""},
		{[]string{"parse", "-h"}, 0, "", "-packages"},
		{[]string{"parse", "-packages", packages, "-ast", good}, 0, "== " + good + "\nFile", ""},
		{[]string{"parse", "-packages", packages, "-ast", good}, 0, "Full: morph.lifecycle.lifecycle", ""},
		{[]string{"parse", "-packages", packages, "-ast", bad}, 1, "== " + bad, "not imported"},
		{[]string{"parse", "-packages", packages, good, bad}, 1, "", "'clock' is not imported. It is declared by morph.time"},
		{[]string{"parse", "-packages", packages, filepath.Join(tmp, "none.morph")}, 1, "", "no such file"},
	}
	for _, c := range cases {
		var out, errs strings.Builder
		code := run(c.args, &out, &errs)
		if code != c.code || !strings.Contains(out.String(), c.out) || !strings.Contains(errs.String(), c.errs) {
			t.Errorf("run(%q) = %d\nstdout: %s\nstderr: %s\nwant %d, stdout with %q, stderr with %q",
				c.args, code, out.String(), errs.String(), c.code, c.out, c.errs)
		}
		if c.errs == "" && errs.Len() > 0 {
			t.Errorf("run(%q): unexpected stderr: %s", c.args, errs.String())
		}
	}
}

func write(t *testing.T, path, src string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
}
