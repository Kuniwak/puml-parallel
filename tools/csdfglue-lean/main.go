package main

import (
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/leangluecmd"
)

func main() {
	tools.NewCommandFunc(
		leangluecmd.NewParseOptionsFunc(),
		leangluecmd.NewMainFunc(),
	).Run()
}
