package csdfeventscmd

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/eventlist"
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

		diagrams, err := coreio.LoadAll(opts.Files, coreio.NoLift)
		if err != nil {
			return fmt.Errorf("csdfeventscmd.NewMainFunc: %w", err)
		}

		if err := eventlist.Write(inout.Stdout, eventlist.Entries(diagrams, eventlist.Query{OnlyCommon: opts.OnlyCommon, Fields: opts.Fields}), opts.Format); err != nil {
			return fmt.Errorf("csdfeventscmd.NewMainFunc: %w", err)
		}
		return nil
	}
}
