package csdfparsecmd

import (
	"bytes"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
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

		tree, err := coreio.ParseBytesWith(opts.Path, bytes.NewReader(opts.Bytes), csdf.ParseRepresentations)
		if err != nil {
			return fmt.Errorf("csdfparsecmd.NewMainFunc: %w", err)
		}
		raw, err := cst.MarshalSyntaxTree(tree)
		if err != nil {
			return fmt.Errorf("csdfparsecmd.NewMainFunc: %w", err)
		}
		fmt.Fprintln(inout.Stdout, string(raw))
		return nil
	}
}
