// Package csdfirsymcmd is the command csdfirsym, a pass over CSDF-IR: it
// reads a diagram's JSON on its standard input, judges the declaration of
// SYMMETRIC of the checks data, and writes the diagram annotated with
// what renaming a state reads (explore.SymmetryAnnotated), which a
// driver's --symmetry reads.
package csdfirsymcmd

import (
	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/tools/checkspass"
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
	return checkspass.NewMainFunc(annotated)
}

var _ explore.Side = (*gluelaunch.Lazy)(nil)

// annotated is the diagram of in annotated with its symmetry, the glue
// asked what only the language tells: the types by checks, an atom by
// symmetric, the checks code by module_symmetric when the data names a
// function of code and nothing (explore.NoCodeTellsApart) when it names
// none, and a function of the environment tried of every value of its
// arguments (explore.ReadsNoBody).
func annotated(in checkspass.Input) ([]byte, error) {
	types, err := in.Data.TypesGiven(in.Glue.Types)
	if err != nil {
		return nil, err
	}
	c, err := in.Data.Glue(types)
	if err != nil {
		return nil, err
	}
	module := explore.ModuleTellsApart(in.Glue.ModuleSymmetric)
	if len(in.Data.Code()) == 0 {
		module = explore.NoCodeTellsApart
	}
	answers := explore.Symmetry{TellsApart: in.Glue.Symmetric, ModuleTellsApart: module, EnvironmentTellsApart: explore.ReadsNoBody}
	return explore.SymmetryAnnotated(in.Raw, in.Diagram, c, in.Glue, answers)
}
