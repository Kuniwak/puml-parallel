package main

import (
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/nlgluecmd"
)

func main() {
	tools.NewCommandFunc(
		nlgluecmd.NewParseOptionsFunc("ja"),
		nlgluecmd.NewMainFunc("ja"),
	).Run()
}
