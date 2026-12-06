package main

import (
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfiremit/csdfiremitcmd"
)

func main() {
	tools.NewCommandFunc(csdfiremitcmd.NewParseOptionsFunc(), csdfiremitcmd.NewMainFunc()).Run()
}
