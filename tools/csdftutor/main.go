package main

import (
	"github.com/Kuniwak/puml-parallel/v12/tools"
	"github.com/Kuniwak/puml-parallel/v12/tools/csdftutor/csdftutorcmd"
)

func main() {
	tools.NewCommandFunc(
		csdftutorcmd.NewParseOptionsFunc(),
		csdftutorcmd.NewMainFunc(),
	).Run()
}
