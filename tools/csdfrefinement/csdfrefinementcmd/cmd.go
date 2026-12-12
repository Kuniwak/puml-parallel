package csdfrefinementcmd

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
			return toolobligation.Obligation(opts.Prover, proofmodel.KindRefinement, proofmodel.Mode(opts.Mode), []toolinput.FileInput{opts.Spec, opts.Impl}, inout)
		}
		// Compile the proof obligation to the selected target and exit 0. Whether
		// the refinement holds depends on the environment - the atoms, functions
		// and types - which this tool does not interpret, so it never decides the
		// verdict via exit status.
		return toolprover.WithProver(opts.Prover, opts.Target, inout, func(p toolprover.Prover) error {
			return toolglue.WithLift(opts.Glue, inout, func(other coreio.Lift) error {
				lift := p.LiftOr(opts.Target, other)
				spec, err := coreio.ReadBytes(opts.Spec.Name, bytes.NewReader(opts.Spec.Bytes), lift)
				if err != nil {
					return fmt.Errorf("csdfrefinementcmd.NewMainFunc: spec: %w", err)
				}
				impl, err := coreio.ReadBytes(opts.Impl.Name, bytes.NewReader(opts.Impl.Bytes), lift)
				if err != nil {
					return fmt.Errorf("csdfrefinementcmd.NewMainFunc: impl: %w", err)
				}
				if err := target.CompileDiagrams(p.Out, opts.Mode, spec, impl, opts.Target, p.Define); err != nil {
					return fmt.Errorf("csdfrefinementcmd.NewMainFunc: %w", err)
				}
				return nil
			})
		})
	}
}
