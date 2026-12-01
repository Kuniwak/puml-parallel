package csdfparallelcmd

import (
	"errors"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v11/cli"
	"github.com/Kuniwak/puml-parallel/v11/csdf/core"
	"github.com/Kuniwak/puml-parallel/v11/csdf/coreio"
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

		diagrams, err := coreio.LoadAll(opts.Files)
		if err != nil {
			return fmt.Errorf("csdfparallelcmd.NewMainFunc: %w", err)
		}

		composite, err := core.ComposeAll(diagrams, opts.Sync)
		var sent *core.SentInputError
		if errors.As(err, &sent) {
			return &tools.ExitStatusError{Status: 2, Message: sent.Error()}
		}
		if err != nil {
			return fmt.Errorf("csdfparallelcmd.NewMainFunc: %w", err)
		}
		composite.Name = tools.GeneratedBy("csdfparallel", opts.Args)

		text, err := coreio.WriteCanonical(composite)
		if err != nil {
			return fmt.Errorf("csdfparallelcmd.NewMainFunc: %w", err)
		}
		fmt.Fprint(inout.Stdout, text)
		return nil
	}
}
