package csdflayoutcmd

import (
	"encoding/json"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/pngsrc"
	"github.com/Kuniwak/puml-parallel/v14/puml/layout"
	"github.com/Kuniwak/puml-parallel/v14/puml/state"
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
			return fmt.Errorf("csdflayoutcmd.NewMainFunc: reading PlantUML source: %w", err)
		}
		// csdflayout lays out a PlantUML state diagram csdf.Parse may not
		// read; it is asked only whether the diagram declares
		// representations, which csdflayout refuses as csdf.Parse does.
		if _, err := csdf.Parse(opts.Path, source); csdf.DeclaresRepresentations(err) {
			return fmt.Errorf("csdflayoutcmd.NewMainFunc: %w", err)
		}
		files := state.FileIncluder(opts.Base)
		// The diagram's own !include lines are read relative to -base, those
		// of an included file relative to that file.
		include := func(from, path string) (string, []byte, error) {
			if from == opts.Path {
				from = ""
			}
			return files(from, path)
		}
		d, err := state.Parse(opts.Path, []byte(source), include)
		if err != nil {
			return fmt.Errorf("csdflayoutcmd.NewMainFunc: %w", err)
		}
		for _, w := range d.Warnings {
			where := fmt.Sprintf("line %d", w.Line)
			if w.File != "" {
				where = fmt.Sprintf("%s: line %d", w.File, w.Line)
			}
			fmt.Fprintf(inout.Stderr, "Warning: %s: %s\n", where, w.Text)
		}
		raw, err := json.Marshal(layout.Layout(d, layout.Options{Direction: opts.Direction}))
		if err != nil {
			return fmt.Errorf("csdflayoutcmd.NewMainFunc: %w", err)
		}
		fmt.Fprintln(inout.Stdout, string(raw))
		return nil
	}
}
