package main

import (
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfhide/csdfhidecmd"
)

func main() {
	tools.NewCommandFunc(
		csdfhidecmd.NewParseOptionsFunc(),
		csdfhidecmd.NewMainFunc(),
	).Run()
}
