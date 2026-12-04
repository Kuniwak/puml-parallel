package main

import (
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfcompplantuml/csdfcompplantumlcmd"
)

func main() {
	tools.NewCommandFunc(
		csdfcompplantumlcmd.NewParseOptionsFunc(),
		csdfcompplantumlcmd.NewMainFunc(),
	).Run()
}
