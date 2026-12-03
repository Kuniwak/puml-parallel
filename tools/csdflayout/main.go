package main

import (
	"github.com/Kuniwak/puml-parallel/v13/tools"
	"github.com/Kuniwak/puml-parallel/v13/tools/csdflayout/csdflayoutcmd"
)

func main() {
	tools.NewCommandFunc(
		csdflayoutcmd.NewParseOptionsFunc(),
		csdflayoutcmd.NewMainFunc(),
	).Run()
}
