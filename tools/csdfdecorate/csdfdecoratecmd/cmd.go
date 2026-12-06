package csdfdecoratecmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/decorate"
	"github.com/Kuniwak/puml-parallel/v14/pngsrc"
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
		source, err := pngsrc.Extract(opts.Bytes)
		if err != nil {
			return fmt.Errorf("csdfdecoratecmd.NewMainFunc: reading PlantUML source: %w", err)
		}
		var out string
		err = tools.WithSpelling(opts.Glue.Command, inout, func(lift coreio.Lift, spell core.Spell) error {
			var err error
			out, err = decorated(source, opts.Dir, opts.Includes, opts.Words, lift, spell)
			return err
		})
		if err != nil {
			return fmt.Errorf("csdfdecoratecmd.NewMainFunc: %w", err)
		}
		fmt.Fprint(inout.Stdout, out)
		return nil
	}
}

// decorated is source decorated in w, its !include lines read relative to
// dir (decorate.Source). With includes, a promoted diagram's local
// diagrams are written there decorated too, each at the path its !include
// writes, and the !include reads it there (decorate.WithIncludes).
func decorated(source, dir, includes string, w decorate.Words, lift coreio.Lift, spell core.Spell) (string, error) {
	include := coreio.FileIncluder(dir)
	if includes == "" {
		return decorate.Source(source, include, lift, w, spell)
	}
	out, locals, err := decorate.WithIncludes(source, include, coreio.FileIncluder, includes, lift, w, spell)
	if err != nil {
		return "", err
	}
	for target, local := range locals {
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(target, local, 0o644); err != nil {
			return "", err
		}
	}
	return out, nil
}
