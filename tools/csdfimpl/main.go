package main

import (
	"github.com/Kuniwak/puml-parallel/v12/tools"
	"github.com/Kuniwak/puml-parallel/v12/tools/csdfimpl/csdfimplcmd"
)

func main() {
	tools.NewCommandFunc(
		csdfimplcmd.NewParseOptionsFunc(),
		csdfimplcmd.NewMainFunc(),
	).Run()
}
