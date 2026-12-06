package main

import (
	"os"

	"golang.org/x/tools/go/packages"

	"github.com/mocoarow/cocotola-1.26/tools/archfit"
)

func main() {
	cfg := &packages.Config{
		Mode:       packages.LoadAllSyntax,
		Context:    nil,
		Logf:       nil,
		Dir:        "",
		Env:        nil,
		BuildFlags: nil,
		Fset:       nil,
		ParseFile:  nil,
		Tests:      false,
		Overlay:    nil,
	}

	os.Exit(archfit.Run(os.Args[1:], cfg, os.Stdout, os.Stderr))
}
