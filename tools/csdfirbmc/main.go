package main

import (
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfirbmc/csdfirbmccmd"
)

func main() {
	tools.NewCommandFunc(
		csdfirbmccmd.NewParseOptionsFunc(),
		csdfirbmccmd.NewMainFunc(),
	).Run()
}
