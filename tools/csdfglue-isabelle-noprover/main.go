package main

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
	"github.com/Kuniwak/puml-parallel/v14/tools/provergluecmd"
)

func main() {
	provergluecmd.NewCommandFunc(target.NameIsabelle).Run()
}
