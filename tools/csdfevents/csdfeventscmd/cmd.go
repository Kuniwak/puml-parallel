package csdfeventscmd

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v12/cli"
	"github.com/Kuniwak/puml-parallel/v12/csdf/core"
	"github.com/Kuniwak/puml-parallel/v12/csdf/coreio"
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

		diagrams, err := coreio.LoadAll(opts.Files, coreio.NoLift)
		if err != nil {
			return fmt.Errorf("csdfeventscmd.NewMainFunc: %w", err)
		}

		var events []string
		if opts.OnlyCommon {
			events = core.CommonChannels(diagrams)
		} else {
			events = core.AllChannels(diagrams)
		}

		for _, event := range events {
			fmt.Fprintln(inout.Stdout, event)
		}
		return nil
	}
}
