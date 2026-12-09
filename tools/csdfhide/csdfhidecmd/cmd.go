package csdfhidecmd

import (
	"bytes"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/composition"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolglue"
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

		return toolglue.WithComposing(opts.Glue, inout, func(composing rendering.Composing) error {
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
	text, err := composition.Hide(composing, opts.Input.Name, bytes.NewReader(opts.Input.Bytes), opts.Channels)
	if err != nil {
		return err
	}
	fmt.Fprint(inout.Stdout, text)
	return nil
}
