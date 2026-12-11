package main

import (
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfirbmclift/csdfirbmcliftcmd"
)

func main() {
	tools.NewCommandFunc(csdfirbmcliftcmd.NewParseOptionsFunc(), csdfirbmcliftcmd.NewMainFunc()).Run()
}
