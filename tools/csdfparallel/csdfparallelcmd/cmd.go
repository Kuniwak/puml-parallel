package csdfparallelcmd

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
		if err := compose(opts, composing, inout); err != nil {
			return tools.RenderingExit(fmt.Errorf("csdfparallelcmd.NewMainFunc: %w", err))
		}
		return nil
	}
}

// compose prints the composite of the diagrams opts names, its clauses
// read and written as composing says.
func compose(opts *Options, composing rendering.Composing, inout *cli.ProcInout) error {
	diagrams, err := coreio.LoadAllLifted(opts.Files, composing.Lift)
	if err != nil {
		return err
	}
	language, err := composing.Language(diagrams)
	if err != nil {
		return err
	}
	composite, err := core.ComposeAll(diagrams, opts.Sync)
	if err != nil {
		return err
	}
	composite.Name = tools.GeneratedBy("csdfparallel", opts.Args)
	written, err := composing.Write(composite, language)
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
