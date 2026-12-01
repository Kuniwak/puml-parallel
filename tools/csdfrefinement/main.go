package main

import (
	"github.com/Kuniwak/puml-parallel/v10/tools"
	"github.com/Kuniwak/puml-parallel/v10/tools/csdfrefinement/csdfrefinementcmd"
)

func main() {
	tools.NewCommandFunc(
		csdfrefinementcmd.NewParseOptionsFunc(),
		csdfrefinementcmd.NewMainFunc(),
	).Run()
}
