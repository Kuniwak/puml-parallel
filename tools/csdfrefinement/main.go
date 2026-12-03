package main

import (
	"github.com/Kuniwak/puml-parallel/v13/tools"
	"github.com/Kuniwak/puml-parallel/v13/tools/csdfrefinement/csdfrefinementcmd"
)

func main() {
	tools.NewCommandFunc(
		csdfrefinementcmd.NewParseOptionsFunc(),
		csdfrefinementcmd.NewMainFunc(),
	).Run()
}
