package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/morphaion/core/morph/ast"
	"github.com/morphaion/core/morph/load"
	"github.com/morphaion/core/morph/parser"
	"github.com/morphaion/core/morph/source/dir"
)

const usage = `usage: morph parse [-ast] [-packages dir] file...`

// run is the command without the process around it: it returns the exit
// code, 0 when every file parses, 1 when one does not, 2 on misuse.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] != "parse" {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	fs := flag.NewFlagSet("parse", flag.ContinueOnError)
	fs.SetOutput(stderr)
	showAST := fs.Bool("ast", false, "print the syntax tree of each file")
	packages := fs.String("packages", defaultPackages(), "directory of the standard packages")
	if err := fs.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() == 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	p := parser.New(load.New(dir.New(*packages)))
	code := 0
	for _, name := range fs.Args() {
		src, err := os.ReadFile(name)
		if err != nil {
			fmt.Fprintln(stderr, err)
			code = 1
			continue
		}
		f, err := p.Parse(name, src)
		if err != nil {
			fmt.Fprintln(stderr, err)
			code = 1
		}
		if *showAST && f != nil {
			fmt.Fprintf(stdout, "== %s\n%s\n", name, ast.Dump(f))
		}
	}
	return code
}

func defaultPackages() string {
	if spec := os.Getenv("MORPH_SPEC"); spec != "" {
		return filepath.Join(spec, "packages")
	}
	return filepath.Join("..", "spec", "packages")
}
