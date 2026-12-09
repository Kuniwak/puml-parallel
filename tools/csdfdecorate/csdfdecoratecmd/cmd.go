package csdfdecoratecmd

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/decorate"
	"github.com/Kuniwak/puml-parallel/v14/pngsrc"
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
		source, err := pngsrc.Extract(bytes.NewReader(opts.Input.Bytes))
		if err != nil {
			return fmt.Errorf("csdfdecoratecmd.NewMainFunc: reading PlantUML source: %w", err)
		}
		var out string
		err = toolglue.WithSpelling(opts.Glue.Glues, inout, func(lift coreio.Lift, spell core.Spell) error {
			var err error
			out, err = decorate.File(opts.Input.Name, strings.NewReader(source), opts.Dir, opts.Includes, lift, opts.Words, spell, decorate.WriteFile)
			return err
		})
		if err != nil {
			return fmt.Errorf("csdfdecoratecmd.NewMainFunc: %w", err)
		}
		fmt.Fprint(inout.Stdout, out)
		return nil
	}
}
