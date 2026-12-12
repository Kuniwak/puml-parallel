package main

import (
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfinvariant/csdfinvariantcmd"
)

func main() {
	tools.NewCommandFunc(
		csdfinvariantcmd.NewParseOptionsFunc(),
		csdfinvariantcmd.NewMainFunc(),
	).Run()
}
