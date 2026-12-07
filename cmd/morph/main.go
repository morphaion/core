// Command morph works with Morph source files.
//
//	morph parse [-ast] [-packages dir] file...
//
// parse reads each file with the kinds of the packages it imports and
// prints every error, or with -ast the syntax tree. The packages are read
// from -packages, by default $MORPH_SPEC/packages or ../spec/packages.
package main

import (
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
