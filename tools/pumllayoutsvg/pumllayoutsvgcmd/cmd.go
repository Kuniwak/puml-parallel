package pumllayoutsvgcmd

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/puml/layout"
	"github.com/Kuniwak/puml-parallel/v14/puml/svg"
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

		if _, err := layout.Read(opts.Bytes, "pumllayoutsvg"); err != nil {
			return err
		}
		out, err := svg.RenderBy(opts.JSCmd, opts.Bytes, inout.Stderr)
		if err != nil {
			return err
		}
		_, err = inout.Stdout.Write(out)
		return err
	}
}
