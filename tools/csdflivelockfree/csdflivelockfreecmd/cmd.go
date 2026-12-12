package csdflivelockfreecmd

import (
	"bytes"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
	"github.com/Kuniwak/puml-parallel/v14/csdf/proofmodel"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolglue"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolinput"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolobligation"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolprover"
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

		if opts.Target == "" {
			return toolobligation.Obligation(opts.Prover, proofmodel.KindLivelockFree, "", []toolinput.FileInput{opts.Input}, inout)
		}
		// Compile the proof obligation to the selected target and exit 0. Livelock
		// freedom depends on the environment - the atoms, functions and types - which
		// this tool does not interpret, so it never decides the verdict via exit status.
		return toolprover.WithProver(opts.Prover, opts.Target, inout, func(p toolprover.Prover) error {
			return toolglue.WithLift(opts.Glue, inout, func(lift coreio.Lift) error {
				diagram, err := coreio.ReadBytes(opts.Input.Name, bytes.NewReader(opts.Input.Bytes), p.LiftOr(opts.Target, lift))
				if err != nil {
					return fmt.Errorf("csdflivelockfreecmd.NewMainFunc: %w", err)
				}
				if err := target.CompileDiagram(p.Out, diagram, opts.Target, p.Define); err != nil {
					return fmt.Errorf("csdflivelockfreecmd.NewMainFunc: %w", err)
				}
				return nil
			})
		})
	}
}
