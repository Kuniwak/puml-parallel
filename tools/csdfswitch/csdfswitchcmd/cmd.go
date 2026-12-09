package csdfswitchcmd

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/pngsrc"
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

		source, err := pngsrc.Extract(bytes.NewReader(opts.Bytes))
		if err != nil {
			return fmt.Errorf("csdfswitchcmd.NewMainFunc: reading PlantUML source: %w", err)
		}
		out, err := csdf.Switch(opts.Path, strings.NewReader(source), opts.Representation)
		if err != nil {
			return fmt.Errorf("csdfswitchcmd.NewMainFunc: %w", err)
		}
		fmt.Fprint(inout.Stdout, out)
		return nil
	}
}
