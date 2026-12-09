package csdfcompplantumlcmd

import (
	"bytes"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/compexpr"
	"github.com/Kuniwak/puml-parallel/v14/csdf/composition"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v14/tools"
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

		expr, err := compexpr.ParseExpr(bytes.NewReader(opts.Bytes))
		if err != nil {
			return fmt.Errorf("csdfcompplantumlcmd.NewMainFunc: %w", err)
		}

		return toolglue.WithComposing(opts.Glue, inout, func(composing rendering.Composing) error {
			text, err := composition.ComposeTree(composing, expr, opts.BaseDir, tools.GeneratedBy("csdfcompplantuml", opts.Args))
			if err != nil {
				return fmt.Errorf("csdfcompplantumlcmd.NewMainFunc: %w", err)
			}
			fmt.Fprint(inout.Stdout, text)
			return nil
		})
	}
}
