// Package csdfirsymcmd is the command csdfirsym, a pass over CSDF-IR: it
// reads a diagram's JSON on its standard input, judges the declaration of
// SYMMETRIC of the checks data, and writes the diagram annotated with
// what renaming a state reads (explore.SymmetryAnnotated), which a
// driver's --symmetry reads.
package csdfirsymcmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/checkspass"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

// Name is the command's name.
const Name = "csdfirsym"

// Summary is the line csdfhelp says the command in.
const Summary = "Judges the symmetric types of the checks data and annotates a diagram's JSON with what a driver's symmetry reduction renames."

// NewParseOptionsFunc parses the command's options.
func NewParseOptionsFunc() cli.ParseOptionsFunc[*checkspass.Options] {
	return checkspass.NewParseOptionsFunc(Name, checkspass.Usage{Head: `Usage: %[1]s [options] CHECKS < DIAGRAM.json > ANNOTATED.json

Reads a diagram, as csdfpromote -format json prints it, on the standard
input, judges the declaration of SYMMETRIC of the checks data CHECKS as
csdfirbmc --symmetry does, and writes the diagram to the standard output
annotated with what the symmetry reduction of a driver's --symmetry
renames a state by ("annotations": {"csdfirsym": {"symmetry": {"groups":
[[ID, ...], ...], "names": [...], "fields": [...], "maps": [...]}}}): the
IDs of each symmetric type, and the variables, the fields of an instance
and the maps an ID indexes that may hold one. The states and the traces a
walk finds are those of csdfirbmc --symmetry.

The declaration is refused, with exit 2 and why, when anything could
tell two IDs apart: a type not closed under renaming them, a literal
naming one, an atom the glue says tells them apart (the protocol's
symmetric), a function of the environment that renaming does not commute
with, tried of every value of its arguments (apply, decide), or the
checks code the data names (module_symmetric).

What only the language tells is asked of the glue of the language the
diagram records: the one -evaluator gives for it, else csdfglue-LANG on
the PATH; a diagram recording no language takes the one glue given. The
glue is started at the first question only: a diagram of no atom
reading an ID, with checks data naming no function, asks none.

Options:
`, Examples: `Examples:
  $ %[1]s -evaluator 'go=csdfglue-go defs.go' checks.json < lamps.json > annotated.json
  $ csdfiremit -evaluator 'go=csdfglue-go defs.go' -o model annotated.json checks.json
`})
}

// NewMainFunc writes the annotated diagram.
func NewMainFunc() cli.MainFunc[*checkspass.Options] {
	return func(opts *checkspass.Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}
		if err := run(opts, inout); err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		return nil
	}
}

func run(opts *checkspass.Options, inout *cli.ProcInout) (err error) {
	raw, err := io.ReadAll(inout.Stdin)
	if err != nil {
		return err
	}
	var doc core.DiagramDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		return fmt.Errorf("the standard input: %w", err)
	}
	d, err := doc.Diagram()
	if err != nil {
		return fmt.Errorf("the standard input: %w", err)
	}
	text, err := os.ReadFile(opts.Checks)
	if err != nil {
		return err
	}
	data, err := checks.ReadData(bytes.NewReader(text))
	if err != nil {
		return fmt.Errorf("%s: %w", opts.Checks, err)
	}
	c, err := data.Glue()
	if err != nil {
		return fmt.Errorf("%s: %w", opts.Checks, err)
	}
	g := &lazyGlue{given: opts.Glues, recorded: d.Language, data: text, env: inout.Env, stderr: inout.Stderr}
	defer func() { err = errors.Join(err, g.close()) }()
	out, err := explore.SymmetryAnnotated(bytes.NewReader(raw), c, g, g.answers(len(data.Functions()) > 0))
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(inout.Stdout, "%s\n", out)
	return err
}
