package main

import (
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/proofgluecmd"
)

func main() {
	tools.NewCommandFunc(proofgluecmd.NewParseOptionsFunc(proofgluecmd.Isabelle), proofgluecmd.NewMainFunc(proofgluecmd.Isabelle)).Run()
}
