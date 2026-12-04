package main

import (
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluecmd"
)

func main() {
	tools.NewCommandFunc(
		gluecmd.NewParseOptionsFunc(csdfbmc.GlueJa),
		gluecmd.NewMainFunc(csdfbmc.GlueJa),
	).Run()
}
