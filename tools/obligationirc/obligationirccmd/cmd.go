package obligationirccmd

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
	"github.com/Kuniwak/puml-parallel/v14/tools"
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

		ir, err := obligationir.ReadLivelockFree(opts.Bytes)
		if err != nil {
			return fmt.Errorf("obligationirccmd.NewMainFunc: invalid obligation IR JSON: %w", err)
		}

		return tools.WithProver(opts.Prover, opts.Target, inout, func(p tools.Prover) error {
			if err := target.Compile(inout.Stdout, ir, opts.Target, p.Define); err != nil {
				return fmt.Errorf("obligationirccmd.NewMainFunc: %w", err)
			}
			return nil
		})
	}
}
