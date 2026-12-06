package main

import (
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/pumllayout/pumllayoutcmd"
)

func main() {
	tools.NewCommandFunc(
		pumllayoutcmd.NewParseOptionsFunc(),
		pumllayoutcmd.NewMainFunc(),
	).Run()
}
