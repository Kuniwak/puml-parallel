package csdfswitchcmd

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v12/cli"
	"github.com/Kuniwak/puml-parallel/v12/csdf"
	"github.com/Kuniwak/puml-parallel/v12/pngsrc"
	"github.com/Kuniwak/puml-parallel/v12/version"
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

		source, err := pngsrc.Extract(opts.Bytes)
		if err != nil {
			return fmt.Errorf("csdfswitchcmd.NewMainFunc: reading PlantUML source: %w", err)
		}
		out, err := csdf.Switch(opts.Path, source, opts.Representation)
		if err != nil {
			return fmt.Errorf("csdfswitchcmd.NewMainFunc: %w", err)
		}
		fmt.Fprint(inout.Stdout, out)
		return nil
	}
}
