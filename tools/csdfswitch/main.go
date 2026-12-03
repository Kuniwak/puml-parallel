package main

import (
	"github.com/Kuniwak/puml-parallel/v12/tools"
	"github.com/Kuniwak/puml-parallel/v12/tools/csdfswitch/csdfswitchcmd"
)

func main() {
	tools.NewCommandFunc(
		csdfswitchcmd.NewParseOptionsFunc(),
		csdfswitchcmd.NewMainFunc(),
	).Run()
}
