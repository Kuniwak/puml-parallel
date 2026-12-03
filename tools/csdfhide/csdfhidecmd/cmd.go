package csdfhidecmd

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v13/cli"
	"github.com/Kuniwak/puml-parallel/v13/csdf/composition"
	"github.com/Kuniwak/puml-parallel/v13/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v13/tools"
	"github.com/Kuniwak/puml-parallel/v13/version"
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

		return tools.WithComposing(opts.Glue, inout, func(composing rendering.Composing) error {
			if err := hide(opts, composing, inout); err != nil {
				return fmt.Errorf("csdfhidecmd.NewMainFunc: %w", err)
			}
			return nil
		})
	}
}

// hide prints the diagram opts gives with its channels hidden, its clauses
// read and written as composing says.
func hide(opts *Options, composing rendering.Composing, inout *cli.ProcInout) error {
	text, err := composition.Hide(composing, opts.Bytes, opts.Channels)
	if err != nil {
		return err
	}
	fmt.Fprint(inout.Stdout, text)
	return nil
}
