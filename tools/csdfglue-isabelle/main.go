package main

import (
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/isabellegluecmd"
)

func main() {
	tools.NewCommandFunc(
		isabellegluecmd.NewParseOptionsFunc(),
		isabellegluecmd.NewMainFunc(),
	).Run()
}
