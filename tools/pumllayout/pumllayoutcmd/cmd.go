package pumllayoutcmd

import (
	"encoding/json"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/pngsrc"
	"github.com/Kuniwak/puml-parallel/v14/puml/layout"
	"github.com/Kuniwak/puml-parallel/v14/puml/state"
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
			return fmt.Errorf("pumllayoutcmd.NewMainFunc: reading PlantUML source: %w", err)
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
		doc, warnings, err := layout.LayoutSource(opts.Path, source, include, layout.Options{Direction: opts.Direction})
		if err != nil {
			return fmt.Errorf("pumllayoutcmd.NewMainFunc: %w", err)
		}
		tools.WriteWarnings(inout.Stderr, warnings)
		raw, err := json.Marshal(doc)
		if err != nil {
			return fmt.Errorf("pumllayoutcmd.NewMainFunc: %w", err)
		}
		fmt.Fprintln(inout.Stdout, string(raw))
		return nil
	}
}
