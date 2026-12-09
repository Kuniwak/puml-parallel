package csdfparallelcmd

import (
	"errors"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/composition"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v14/tools"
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
			err := compose(opts, composing, inout)
			var sent *core.SentInputError
			if errors.As(err, &sent) {
				return &tools.ExitStatusError{Status: 2, Message: sent.Error()}
			}
			if err != nil {
				return fmt.Errorf("csdfparallelcmd.NewMainFunc: %w", err)
			}
			return nil
		})
	}
}

// compose prints the composite of the diagrams opts names, its clauses
// read and written as composing says.
func compose(opts *Options, composing rendering.Composing, inout *cli.ProcInout) error {
	text, err := composition.Compose(composing, opts.Files, opts.Sync, tools.GeneratedBy("csdfparallel", opts.Args))
	if err != nil {
		return err
	}
	fmt.Fprint(inout.Stdout, text)
	return nil
}
