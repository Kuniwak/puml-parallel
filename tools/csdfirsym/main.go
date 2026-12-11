package main

import (
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfirsym/csdfirsymcmd"
)

func main() {
	tools.NewCommandFunc(csdfirsymcmd.NewParseOptionsFunc(), csdfirsymcmd.NewMainFunc()).Run()
}
