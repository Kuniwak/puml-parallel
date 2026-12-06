package pumllayoutsvgcmd

import (
	"encoding/json"
	"fmt"
	"os"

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

		var doc layout.Doc
		if err := json.Unmarshal(opts.Bytes, &doc); err != nil {
			return fmt.Errorf("the input is no JSON pumllayout writes: %v", err)
		}
		if doc.Kind != layout.DocKind {
			return fmt.Errorf("the input is of the kind %q, not %q", doc.Kind, layout.DocKind)
		}
		if doc.Version != layout.DocVersion {
			return fmt.Errorf("the input is of version %d, and this pumllayoutsvg reads version %d", doc.Version, layout.DocVersion)
		}
		dir, err := os.MkdirTemp("", "pumllayoutsvg-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(dir)
		entry, err := svg.WriteScript(dir)
		if err != nil {
			return err
		}
		out, err := svg.RenderBy(opts.JSCmd, entry, inout.Stderr)(opts.Bytes)
		if err != nil {
			return err
		}
		_, err = inout.Stdout.Write(out)
		return err
	}
}
