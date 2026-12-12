package main

import (
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfdeadlockfree/csdfdeadlockfreecmd"
)

func main() {
	tools.NewCommandFunc(
		csdfdeadlockfreecmd.NewParseOptionsFunc(),
		csdfdeadlockfreecmd.NewMainFunc(),
	).Run()
}
