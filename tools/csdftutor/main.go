package main

import (
	"github.com/Kuniwak/puml-parallel/v10/tools"
	"github.com/Kuniwak/puml-parallel/v10/tools/csdftutor/csdftutorcmd"
)

func main() {
	tools.NewCommandFunc(
		csdftutorcmd.NewParseOptionsFunc(),
		csdftutorcmd.NewMainFunc(),
	).Run()
}
