package main

import (
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/cspmcsdf/cspmcsdfcmd"
)

func main() {
	tools.NewCommandFunc(
		cspmcsdfcmd.NewParseOptionsFunc(),
		cspmcsdfcmd.NewMainFunc(),
	).Run()
}
