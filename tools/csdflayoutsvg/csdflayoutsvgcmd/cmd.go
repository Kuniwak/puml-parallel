package csdflayoutsvgcmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"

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
			return fmt.Errorf("the input is no JSON csdflayout writes: %v", err)
		}
		if doc.Kind != layout.DocKind {
			return fmt.Errorf("the input is of the kind %q, not %q", doc.Kind, layout.DocKind)
		}
		if doc.Version != layout.DocVersion {
			return fmt.Errorf("the input is of version %d, and this csdflayoutsvg reads version %d", doc.Version, layout.DocVersion)
		}
		return runScript(opts.JSCmd, opts.Bytes, inout)
	}
}

// runScript runs the renderer by the runtime jsCmd names, giving it the
// drawing on its standard input, and writes the SVG it writes.
func runScript(jsCmd []string, drawing []byte, inout *cli.ProcInout) error {
	dir, err := os.MkdirTemp("", "csdflayoutsvg-")
	if err != nil {
		return fmt.Errorf("csdflayoutsvgcmd.runScript: %w", err)
	}
	defer os.RemoveAll(dir)
	entry, err := svg.WriteScript(dir)
	if err != nil {
		return fmt.Errorf("csdflayoutsvgcmd.runScript: %w", err)
	}
	cmd := exec.Command(jsCmd[0], append(jsCmd[1:], entry)...)
	cmd.Stdin = bytes.NewReader(drawing)
	cmd.Stdout = inout.Stdout
	cmd.Stderr = inout.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("the JavaScript runtime -js-cmd names, %q, failed: %v", jsCmd[0], err)
	}
	return nil
}
