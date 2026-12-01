package main

import (
	"github.com/Kuniwak/puml-parallel/v10/tools"
	"github.com/Kuniwak/puml-parallel/v10/tools/csdflivelockfree/csdflivelockfreecmd"
)

func main() {
	tools.NewCommandFunc(
		csdflivelockfreecmd.NewParseOptionsFunc(),
		csdflivelockfreecmd.NewMainFunc(),
	).Run()
}
