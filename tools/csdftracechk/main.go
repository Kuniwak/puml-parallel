package main

import (
	"github.com/Kuniwak/puml-parallel/v12/tools"
	"github.com/Kuniwak/puml-parallel/v12/tools/csdftracechk/csdftracechkcmd"
)

func main() {
	tools.NewCommandFunc(
		csdftracechkcmd.NewParseOptionsFunc(),
		csdftracechkcmd.NewMainFunc(),
	).Run()
}
