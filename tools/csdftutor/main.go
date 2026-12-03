package main

import (
	"github.com/Kuniwak/puml-parallel/v13/tools"
	"github.com/Kuniwak/puml-parallel/v13/tools/csdftutor/csdftutorcmd"
)

func main() {
	tools.NewCommandFunc(
		csdftutorcmd.NewParseOptionsFunc(),
		csdftutorcmd.NewMainFunc(),
	).Run()
}
