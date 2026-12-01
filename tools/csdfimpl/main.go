package main

import (
	"github.com/Kuniwak/puml-parallel/v11/tools"
	"github.com/Kuniwak/puml-parallel/v11/tools/csdfimpl/csdfimplcmd"
)

func main() {
	tools.NewCommandFunc(
		csdfimplcmd.NewParseOptionsFunc(),
		csdfimplcmd.NewMainFunc(),
	).Run()
}
