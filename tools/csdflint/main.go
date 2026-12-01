package main

import (
	"github.com/Kuniwak/puml-parallel/v10/tools"
	"github.com/Kuniwak/puml-parallel/v10/tools/csdflint/csdflintcmd"
)

func main() {
	tools.NewCommandFunc(
		csdflintcmd.NewParseOptionsFunc(),
		csdflintcmd.NewMainFunc(),
	).Run()
}
