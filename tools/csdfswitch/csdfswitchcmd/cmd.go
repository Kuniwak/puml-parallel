package csdfswitchcmd

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/representation"
	"github.com/Kuniwak/puml-parallel/v14/pngsrc"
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

		source, err := pngsrc.Extract(opts.Bytes)
		if err != nil {
			return fmt.Errorf("csdfswitchcmd.NewMainFunc: reading PlantUML source: %w", err)
		}
		inProcess := representation.Glues{gomarkers.Language: gomarkers.Glue{}}
		return tools.WithRepresentationGlues(inProcess, opts.Evaluators, inout, func(glues representation.Glues) error {
			out, err := csdf.Switch(opts.Path, source, opts.Representation, glues)
			if err != nil {
				return fmt.Errorf("csdfswitchcmd.NewMainFunc: %w", err)
			}
			fmt.Fprint(inout.Stdout, out)
			return nil
		})
	}
}
