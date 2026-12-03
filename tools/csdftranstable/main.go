package main

import (
	"github.com/Kuniwak/puml-parallel/v13/tools"
	"github.com/Kuniwak/puml-parallel/v13/tools/csdftranstable/csdftranstablecmd"
)

func main() {
	tools.NewCommandFunc(
		csdftranstablecmd.NewParseOptionsFunc(),
		csdftranstablecmd.NewMainFunc(),
	).Run()
}
