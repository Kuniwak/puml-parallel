package main

import (
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdftraceconv/csdftraceconvcmd"
)

func main() {
	tools.NewCommandFunc(
		csdftraceconvcmd.NewParseOptionsFunc(),
		csdftraceconvcmd.NewMainFunc(),
	).Run()
}
