package main

import (
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/pumllayoutsync/pumllayoutsynccmd"
)

func main() {
	tools.NewCommandFunc(
		pumllayoutsynccmd.NewParseOptionsFunc(),
		pumllayoutsynccmd.NewMainFunc(),
	).Run()
}
