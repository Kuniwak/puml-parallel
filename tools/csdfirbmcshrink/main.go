package main

import (
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfirbmcshrink/csdfirbmcshrinkcmd"
)

func main() {
	tools.NewCommandFunc(csdfirbmcshrinkcmd.NewParseOptionsFunc(), csdfirbmcshrinkcmd.NewMainFunc()).Run()
}
