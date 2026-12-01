package main

import (
	"github.com/Kuniwak/puml-parallel/v11/tools"
	"github.com/Kuniwak/puml-parallel/v11/tools/csdfsvg/csdfsvgcmd"
)

func main() {
	tools.NewCommandFunc(
		csdfsvgcmd.NewParseOptionsFunc(),
		csdfsvgcmd.NewMainFunc(),
	).Run()
}
