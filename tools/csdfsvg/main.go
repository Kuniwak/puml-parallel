package main

import (
	"github.com/Kuniwak/puml-parallel/v13/tools"
	"github.com/Kuniwak/puml-parallel/v13/tools/csdfsvg/csdfsvgcmd"
)

func main() {
	tools.NewCommandFunc(
		csdfsvgcmd.NewParseOptionsFunc(),
		csdfsvgcmd.NewMainFunc(),
	).Run()
}
