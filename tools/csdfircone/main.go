package main

import (
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfircone/csdfirconecmd"
)

func main() {
	tools.NewCommandFunc(csdfirconecmd.NewParseOptionsFunc(), csdfirconecmd.NewMainFunc()).Run()
}
