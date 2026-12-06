package csdfimplcmd

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/impl/golang"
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

		src := golang.Source{Path: opts.Path, Base: opts.Base, Bytes: opts.Bytes, Formal: opts.Formal}
		var out []byte
		err := tools.WithLift(opts.Glue, inout, func(lift coreio.Lift) error {
			var err error
			if opts.Tree {
				out, err = golang.GenerateTreeSource(src, golang.TreeOptions{Package: opts.Package, Main: mainOf(opts)}, lift)
			} else {
				out, err = golang.GenerateSource(src, golang.Options{Package: opts.Package, Main: mainOf(opts)}, lift, inout.Stderr)
			}
			return err
		})
		if err != nil {
			return fmt.Errorf("csdfimplcmd.NewMainFunc: %w", err)
		}
		_, err = inout.Stdout.Write(out)
		return err
	}
}

// mainOf is the function main opts asks for, nil when none.
func mainOf(opts *Options) *golang.Main {
	if !opts.Main {
		return nil
	}
	return &golang.Main{Outputs: opts.Outputs}
}
