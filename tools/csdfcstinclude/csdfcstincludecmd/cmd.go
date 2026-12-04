package csdfcstincludecmd

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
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

		tree, err := coreio.ReadTreeJSON(opts.Bytes)
		if err != nil {
			return fmt.Errorf("csdfcstincludecmd.NewMainFunc: %w", err)
		}
		base := coreio.BaseOfTree()
		if opts.Base != "" {
			base = coreio.BaseDir(opts.Base)
		}
		resolved, err := coreio.ResolveFileIncludes(tree, base.Of(tree))
		if err != nil {
			return fmt.Errorf("csdfcstincludecmd.NewMainFunc: %w", err)
		}
		raw, err := csdf.MarshalSyntaxTree(resolved)
		if err != nil {
			return fmt.Errorf("csdfcstincludecmd.NewMainFunc: %w", err)
		}
		fmt.Fprintln(inout.Stdout, string(raw))
		return nil
	}
}
