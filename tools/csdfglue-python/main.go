package main

import (
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluecmd"
)

func main() {
	gluecmd.NewCommandFunc(csdfbmc.GluePython).Run()
}
