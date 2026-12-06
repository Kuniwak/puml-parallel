package cspmcsdfcmd

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/cspm"
	"github.com/Kuniwak/puml-parallel/v14/cspm/opsem"
	"github.com/Kuniwak/puml-parallel/v14/cspm/tocsdf"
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

		script, err := cspm.Parse(opts.Path, string(opts.Bytes))
		if err != nil {
			return fmt.Errorf("cspmcsdfcmd.NewMainFunc: %w", err)
		}
		env, err := opsem.Load(script)
		if err != nil {
			return fmt.Errorf("cspmcsdfcmd.NewMainFunc: %w", err)
		}
		text, err := tocsdf.Write(env, opts.Process, opts.MaxStates)
		if err != nil {
			return fmt.Errorf("cspmcsdfcmd.NewMainFunc: %w", err)
		}
		fmt.Fprint(inout.Stdout, text)
		return nil
	}
}
