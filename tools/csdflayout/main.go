package main

import (
	"github.com/Kuniwak/puml-parallel/v9/tools"
	"github.com/Kuniwak/puml-parallel/v9/tools/csdflayout/csdflayoutcmd"
)

func main() {
	tools.NewCommandFunc(
		csdflayoutcmd.NewParseOptionsFunc(),
		csdflayoutcmd.NewMainFunc(),
	).Run()
}
