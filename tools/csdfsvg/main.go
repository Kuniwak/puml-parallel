package main

import (
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfsvg/csdfsvgcmd"
)

func main() {
	tools.NewCommandFunc(
		csdfsvgcmd.NewParseOptionsFunc(),
		csdfsvgcmd.NewMainFunc(),
	).Run()
}
