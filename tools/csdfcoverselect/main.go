package main

import (
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfcoverselect/csdfcoverselectcmd"
)

func main() {
	tools.NewCommandFunc(
		csdfcoverselectcmd.NewParseOptionsFunc(),
		csdfcoverselectcmd.NewMainFunc(),
	).Run()
}
