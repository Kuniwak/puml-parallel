package main

import (
	"github.com/Kuniwak/puml-parallel/v12/tools"
	"github.com/Kuniwak/puml-parallel/v12/tools/csdflayout/csdflayoutcmd"
)

func main() {
	tools.NewCommandFunc(
		csdflayoutcmd.NewParseOptionsFunc(),
		csdflayoutcmd.NewMainFunc(),
	).Run()
}
