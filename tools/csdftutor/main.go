package main

import (
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdftutor/csdftutorcmd"
)

func main() {
	tools.NewCommandFunc(
		csdftutorcmd.NewParseOptionsFunc(),
		csdftutorcmd.NewMainFunc(),
	).Run()
}
