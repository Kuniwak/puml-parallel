package main

import (
	"github.com/Kuniwak/puml-parallel/v12/tools"
	"github.com/Kuniwak/puml-parallel/v12/tools/csdfparse/csdfparsecmd"
)

func main() {
	tools.NewCommandFunc(
		csdfparsecmd.NewParseOptionsFunc(),
		csdfparsecmd.NewMainFunc(),
	).Run()
}
