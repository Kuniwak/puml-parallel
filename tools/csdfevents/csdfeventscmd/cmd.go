package csdfeventscmd

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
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

		if err := eventlist.Write(inout.Stdout, entriesOf(diagrams, opts), opts.Format); err != nil {
			return fmt.Errorf("csdfeventscmd.NewMainFunc: %w", err)
		}
		return nil
	}
}

// entriesOf are what csdfevents prints of diagrams: their channels, or with
// -fields their events with fields, all of them or with -only-common those
// common to every diagram.
func entriesOf(diagrams []*core.Diagram, opts *Options) []string {
	if !opts.Fields {
		if opts.OnlyCommon {
			return core.CommonChannels(diagrams)
		}
		return core.AllChannels(diagrams)
	}
	var events []core.Event
	if opts.OnlyCommon {
		events = core.CommonEvents(diagrams)
	} else {
		events = core.AllEvents(diagrams)
	}
	entries := make([]string, len(events))
	for i, e := range events {
		entries[i] = e.Label()
	}
	return entries
}
