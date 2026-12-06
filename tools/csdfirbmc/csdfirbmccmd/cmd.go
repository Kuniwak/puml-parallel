package csdfirbmccmd

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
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
		if len(opts.Args) > 0 && opts.Args[0] == "go" {
			return runGo(opts.Args[1:], inout)
		}

		python, err := csdfbmc.Interpreter(opts.Python, inout.Env)
		if err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		module, args := csdfbmc.ModuleCheck, opts.Args
		if len(args) > 0 {
			if sub, ok := subcommands[args[0]]; ok {
				module, args = sub, args[1:]
			}
		}
		root, err := csdfbmc.CacheRoot(inout.Env, "CSDFBMC_CACHE")
		if err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		cmd, err := csdfbmc.ModuleCommand(python, root, module, args...)
		if err != nil {
			return fmt.Errorf("csdfirbmccmd.NewMainFunc: %w", err)
		}
		return tools.RunPassthrough(cmd, inout, runRelayingInterrupts, fmt.Sprintf("cannot run %s", python))
	}
}

// subcommands are the modules a first argument names in place of the checker.
var subcommands = map[string]string{"next": csdfbmc.ModuleNext, "shapes": csdfbmc.ModuleShapes}

// runRelayingInterrupts runs cmd passing on to it each SIGINT or SIGTERM
// the launcher gets (csdfbmc.RunRelayingSignals).
func runRelayingInterrupts(cmd *exec.Cmd) error {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)
	return csdfbmc.RunRelayingSignals(cmd, signals)
}
