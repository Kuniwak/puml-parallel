package main

import (
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdffailurechk/csdffailurechkcmd"
)

func main() {
	tools.NewCommandFunc(
		csdffailurechkcmd.NewParseOptionsFunc(),
		csdffailurechkcmd.NewMainFunc(),
	).Run()
}
