package main

import (
	"github.com/Kuniwak/puml-parallel/v13/tools"
	"github.com/Kuniwak/puml-parallel/v13/tools/csdfswitch/csdfswitchcmd"
)

func main() {
	tools.NewCommandFunc(
		csdfswitchcmd.NewParseOptionsFunc(),
		csdfswitchcmd.NewMainFunc(),
	).Run()
}
