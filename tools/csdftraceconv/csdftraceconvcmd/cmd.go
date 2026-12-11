// Package csdftraceconvcmd is the command csdftraceconv: it writes a trace
// TSV, of version 1 or 2, as a trace JSON (docs/GLUE_COMMANDS.md,
// Migration).
package csdftraceconvcmd

import (
	"bytes"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk/tracetsv"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

// versionRow is the first row of a trace TSV of version 2, which one of
// version 1 lacks.
const versionRow = tracetsv.Kind + "\t" + tracetsv.Version + "\n"

func NewMainFunc() cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}

		tsv := opts.Input.Bytes
		if !bytes.HasPrefix(tsv, []byte(tracetsv.Kind+"\t")) {
			tsv = append([]byte(versionRow), tsv...)
		}
		t, err := tracetsv.Read(bytes.NewReader(tsv))
		if err != nil {
			return fmt.Errorf("csdftraceconvcmd.NewMainFunc: %s: %w", opts.Input.Name, err)
		}
		var out bytes.Buffer
		if err := tracechk.WriteJSON(&out, t); err != nil {
			return fmt.Errorf("csdftraceconvcmd.NewMainFunc: %s: %w", opts.Input.Name, err)
		}
		_, err = inout.Stdout.Write(out.Bytes())
		return err
	}
}
