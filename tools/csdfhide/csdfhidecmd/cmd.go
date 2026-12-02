package csdfhidecmd

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v11/cli"
	"github.com/Kuniwak/puml-parallel/v11/csdf/core"
	"github.com/Kuniwak/puml-parallel/v11/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v11/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v11/tools"
	"github.com/Kuniwak/puml-parallel/v11/version"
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

		composing, closeGlue, err := tools.Composing(opts.Glue, inout)
		if err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		defer closeGlue()
		if err := hide(opts, composing, inout); err != nil {
			return tools.RenderingExit(fmt.Errorf("csdfhidecmd.NewMainFunc: %w", err))
		}
		return nil
	}
}

// hide prints the diagram opts gives with its channels hidden, its clauses
// read and written as composing says.
func hide(opts *Options, composing rendering.Composing, inout *cli.ProcInout) error {
	diagram, err := coreio.ReadBytesLifted(opts.Bytes, composing.Lift)
	if err != nil {
		return err
	}
	language, err := composing.Language([]*core.Diagram{diagram})
	if err != nil {
		return err
	}
	hidden, err := core.Hide(diagram, opts.Channels)
	if err != nil {
		return err
	}
	written, err := composing.Write(hidden, language)
	if err != nil {
		return err
	}
	text, err := coreio.WriteCanonical(written)
	if err != nil {
		return err
	}
	fmt.Fprint(inout.Stdout, text)
	return nil
}
