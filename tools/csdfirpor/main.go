package main

import (
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfirpor/csdfirporcmd"
)

func main() {
	tools.NewCommandFunc(csdfirporcmd.NewParseOptionsFunc(), csdfirporcmd.NewMainFunc()).Run()
}
