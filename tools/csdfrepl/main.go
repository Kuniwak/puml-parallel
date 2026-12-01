package main

import (
	"github.com/Kuniwak/puml-parallel/v11/tools"
	"github.com/Kuniwak/puml-parallel/v11/tools/csdfrepl/csdfreplcmd"
)

func main() {
	tools.NewCommandFunc(
		csdfreplcmd.NewParseOptionsFunc(),
		csdfreplcmd.NewMainFunc(),
	).Run()
}
