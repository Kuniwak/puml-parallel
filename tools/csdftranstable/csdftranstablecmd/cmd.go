package csdftranstablecmd

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/transtable"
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

		var diagram *core.Diagram
		err := toolglue.WithLift(opts.Glue, inout, func(lift coreio.Lift) error {
			var err error
			diagram, err = coreio.ReadBytes(opts.Input.Name, bytes.NewReader(opts.Input.Bytes), lift)
			return err
		})
		if err != nil {
			return fmt.Errorf("csdftranstablecmd.NewMainFunc: %w", err)
		}

		table, err := transtable.Build(diagram, opts.Conditions)
		if err != nil {
			return fmt.Errorf("csdftranstablecmd.NewMainFunc: %w", err)
		}

		if len(table.Unreachable) > 0 {
			fmt.Fprintf(inout.Stderr, "warning: unreachable states have no row: %s\n", strings.Join(table.Unreachable, ", "))
		}

		if err := transtable.Write(inout.Stdout, table, opts.Output, opts.Notation); err != nil {
			return fmt.Errorf("csdftranstablecmd.NewMainFunc: %w", err)
		}
		return nil
	}
}
