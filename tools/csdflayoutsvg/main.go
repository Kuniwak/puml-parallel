package main

import (
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdflayoutsvg/csdflayoutsvgcmd"
)

func main() {
	tools.NewCommandFunc(
		csdflayoutsvgcmd.NewParseOptionsFunc(),
		csdflayoutsvgcmd.NewMainFunc(),
	).Run()
}
