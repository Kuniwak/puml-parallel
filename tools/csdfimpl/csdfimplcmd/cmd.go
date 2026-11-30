package csdfimplcmd

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v9/cli"
	"github.com/Kuniwak/puml-parallel/v9/csdf/core"
	"github.com/Kuniwak/puml-parallel/v9/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v9/csdf/impl/golang"
	"github.com/Kuniwak/puml-parallel/v9/version"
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

		diagram, err := coreio.ReadBytes(opts.Bytes)
		if err != nil {
			return fmt.Errorf("csdfimplcmd.NewMainFunc: %w", err)
		}
		formal := map[string]*core.Diagram{}
		for lang, file := range opts.Formal {
			if formal[lang], err = coreio.Load(file); err != nil {
				return fmt.Errorf("csdfimplcmd.NewMainFunc: -formal %s: %w", lang, err)
			}
		}
		src, err := golang.Generate(diagram, golang.Options{Package: opts.Package, Formal: formal})
		if err != nil {
			return fmt.Errorf("csdfimplcmd.NewMainFunc: %w", err)
		}
		_, err = inout.Stdout.Write(src)
		return err
	}
}
