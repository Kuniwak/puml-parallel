package pumllayoutsvgcmd

import (
	"bytes"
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

		if _, err := layout.ReadDoc(bytes.NewReader(opts.Bytes)); err != nil {
			return err
		}
		return svg.WithScript(func(entry string) error {
			out, err := svg.RenderBy(opts.JSCmd, entry, inout.Stderr)(opts.Bytes)
			if err != nil {
				return err
			}
			_, err = inout.Stdout.Write(out)
			return err
		})
	}
}
