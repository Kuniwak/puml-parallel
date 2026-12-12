package csdfimplcmd

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/impl/golang"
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

		src := golang.Source{Path: opts.Path, Base: opts.Base, Bytes: opts.Bytes, Formal: opts.Formal}
		var out []byte
		err := toolglue.WithSpelling(opts.Glue, inout, func(lift coreio.Lift, spell core.Spell) error {
			sourceOpts := golang.SourceOptions{Package: opts.Package, Main: mainOf(opts), Spell: spell}
			if opts.Tree {
				var err error
				out, err = golang.GenerateTreeSource(src, sourceOpts, lift)
				return err
			}
			var warnings []core.Warning
			var err error
			out, warnings, err = golang.GenerateSource(src, sourceOpts, lift)
			for _, w := range warnings {
				fmt.Fprintln(inout.Stderr, w)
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
