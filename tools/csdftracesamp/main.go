package main

import (
	"os/signal"
	"syscall"

	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdftracesamp/csdftracesampcmd"
)

func main() {
	// A closed standard output, as when head has read enough, is to end the
	// run quietly: with SIGPIPE ignored a write to it fails with EPIPE, which
	// the main function takes as the end.
	signal.Ignore(syscall.SIGPIPE)
	tools.NewCommandFunc(
		csdftracesampcmd.NewParseOptionsFunc(),
		csdftracesampcmd.NewMainFunc(csdftracesampcmd.DrawSeed),
	).Run()
}
