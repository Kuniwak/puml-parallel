package main

import (
	"github.com/Kuniwak/puml-parallel/v9/tools"
	"github.com/Kuniwak/puml-parallel/v9/tools/csdftutorial/csdftutorialcmd"
)

func main() {
	tools.NewCommandFunc(
		csdftutorialcmd.NewParseOptionsFunc(),
		csdftutorialcmd.NewMainFunc(),
	).Run()
}
