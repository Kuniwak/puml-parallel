package main

import (
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/pumllayoutlint/pumllayoutlintcmd"
)

func main() {
	tools.NewCommandFunc(
		pumllayoutlintcmd.NewParseOptionsFunc(),
		pumllayoutlintcmd.NewMainFunc(),
	).Run()
}
