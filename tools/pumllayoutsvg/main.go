package main

import (
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/pumllayoutsvg/pumllayoutsvgcmd"
)

func main() {
	tools.NewCommandFunc(
		pumllayoutsvgcmd.NewParseOptionsFunc(),
		pumllayoutsvgcmd.NewMainFunc(),
	).Run()
}
