package main

import (
	"github.com/Kuniwak/puml-parallel/v10/tools"
	"github.com/Kuniwak/puml-parallel/v10/tools/csdfimpl/csdfimplcmd"
)

func main() {
	tools.NewCommandFunc(
		csdfimplcmd.NewParseOptionsFunc(),
		csdfimplcmd.NewMainFunc(),
	).Run()
}
