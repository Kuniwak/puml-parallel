package main

import (
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfglue-go/csdfgluegocmd"
)

func main() {
	tools.NewCommandFunc(csdfgluegocmd.NewParseOptionsFunc(), csdfgluegocmd.NewMainFunc()).Run()
}
