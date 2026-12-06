package pumllayoutcmd

import (
	"encoding/json"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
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
			return fmt.Errorf("pumllayoutcmd.NewMainFunc: reading PlantUML source: %w", err)
		}
		files := state.FileIncluder(opts.Base)
		var included []layout.Included
		// The diagram's own !include lines are read relative to -base, those
		// of an included file relative to that file.
		include := func(from, path string) (string, []byte, error) {
			dir := from
			if from == opts.Path {
				dir = ""
			}
			name, text, err := files(dir, path)
			if err == nil {
				included = append(included, layout.Included{From: from, Path: path, Name: name, Text: string(text)})
			}
			return name, text, err
		}
		d, err := state.Parse(opts.Path, []byte(source), include)
		if err != nil {
			return fmt.Errorf("pumllayoutcmd.NewMainFunc: %w", err)
		}
		for _, w := range d.Warnings {
			where := fmt.Sprintf("line %d", w.Line)
			if w.File != "" {
				where = fmt.Sprintf("%s: line %d", w.File, w.Line)
			}
			fmt.Fprintf(inout.Stderr, "Warning: %s: %s\n", where, w.Text)
		}
		doc := layout.Layout(d, layout.Options{Direction: opts.Direction})
		doc.Source = &layout.Source{Name: opts.Path, Text: source, Includes: included}
		raw, err := json.Marshal(doc)
		if err != nil {
			return fmt.Errorf("pumllayoutcmd.NewMainFunc: %w", err)
		}
		fmt.Fprintln(inout.Stdout, string(raw))
		return nil
	}
}
