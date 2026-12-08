package main

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluecmd"
)

func main() {
	gluecmd.NewCommandFunc(gluelaunch.GluePython).Run()
}
