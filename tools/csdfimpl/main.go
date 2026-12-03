package main

import (
	"github.com/Kuniwak/puml-parallel/v13/tools"
	"github.com/Kuniwak/puml-parallel/v13/tools/csdfimpl/csdfimplcmd"
)

func main() {
	tools.NewCommandFunc(
		csdfimplcmd.NewParseOptionsFunc(),
		csdfimplcmd.NewMainFunc(),
	).Run()
}
