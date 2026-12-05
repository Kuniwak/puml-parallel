package main

import (
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfircover/csdfircovercmd"
)

func main() {
	tools.NewSubcommandFunc(
		"csdfircover",
		csdfircovercmd.Description,
		csdfircovercmd.Subcommands(),
	).Run()
}
