package csdfrepldcmd

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/proto/protoserver"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/tools/repldsock"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolglue"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

func NewMainFunc() cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}

		sock := repldsock.ResolveSocketPath(opts.Sock, inout.Env)
		return toolglue.WithSpelling(opts.Glue.Glues, inout, func(lift coreio.Lift, spell core.Spell) error {
			service := serviceOf(opts, lift, spell)

			interrupts := make(chan os.Signal, 1)
			signal.Notify(interrupts, os.Interrupt, syscall.SIGTERM)
			defer signal.Stop(interrupts)

			return serve(sock, service, inout, interrupts)
		})
	}
}

// serviceOf is the service csdfrepld serves given opts, reading the markers
// of a session's diagram by lift and showing its clauses as spell writes
// them back (docs/NO_BUILTIN_SYNTAX.md, Display).
func serviceOf(opts *Options, lift coreio.Lift, spell core.Spell) *protoserver.Service {
	check := protoserver.EnvironmentCheck(protoserver.AnyEnvironment)
	suggesters := animation.SuggesterFactory(animation.NoSuggesters)
	if opts.Checker.Asks() {
		check = opts.Checker.Agrees
		suggesters = opts.Checker.Suggesters(bmc.RunCsdfbmc)
	}
	return protoserver.NewService(version.Version, opts.Common.Debug(), check, suggesters, lift, spell)
}
