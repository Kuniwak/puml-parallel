package main

import (
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/cspmparse/cspmparsecmd"
)

func main() {
	tools.NewCommandFunc(
		cspmparsecmd.NewParseOptionsFunc(),
		cspmparsecmd.NewMainFunc(),
	).Run()
}
