package cspmparsecmd

import (
	"bytes"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/cspm"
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

		script, err := cspm.Parse(opts.Path, bytes.NewReader(opts.Bytes))
		if err != nil {
			return fmt.Errorf("cspmparsecmd.NewMainFunc: %w", err)
		}
		raw, err := cspm.MarshalSyntaxTree(script)
		if err != nil {
			return fmt.Errorf("cspmparsecmd.NewMainFunc: %w", err)
		}
		fmt.Fprintln(inout.Stdout, string(raw))
		return nil
	}
}
