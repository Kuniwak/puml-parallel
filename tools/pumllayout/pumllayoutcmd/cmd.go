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
		include := state.MainFileIncluder(opts.Path, opts.Base)
		doc, warnings, err := layout.LayoutSource(opts.Path, source, include, layout.Options{Direction: opts.Direction})
		if err != nil {
			return fmt.Errorf("pumllayoutcmd.NewMainFunc: %w", err)
		}
		for _, w := range warnings {
			where := fmt.Sprintf("line %d", w.Line)
			if w.File != "" {
				where = fmt.Sprintf("%s: line %d", w.File, w.Line)
			}
			fmt.Fprintf(inout.Stderr, "Warning: %s: %s\n", where, w.Text)
		}
		raw, err := json.Marshal(doc)
		if err != nil {
			return fmt.Errorf("pumllayoutcmd.NewMainFunc: %w", err)
		}
		fmt.Fprintln(inout.Stdout, string(raw))
		return nil
	}
}
