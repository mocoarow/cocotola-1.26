package main

import (
	"os"

	"github.com/mocoarow/cocotola-1.26/tools/depallow"
)

func main() {
	os.Exit(depallow.Run(os.Args[1:], os.Stdout, os.Stderr))
}
