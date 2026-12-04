package main

import (
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfcstinclude/csdfcstincludecmd"
)

func main() {
	tools.NewCommandFunc(
		csdfcstincludecmd.NewParseOptionsFunc(),
		csdfcstincludecmd.NewMainFunc(),
	).Run()
}
