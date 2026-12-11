// Package csdfirsymcmd is the command csdfirsym, a pass over CSDF-IR: it
// reads a diagram's JSON on its standard input and writes it annotated
// with what renaming a state reads of the declaration of SYMMETRIC of the
// checks data (explore.SymmetryAnnotated), which a driver's --symmetry
// reads. The declaration is the user's assertion: csdflint -checks
// judges it, not csdfirsym, which asks no glue.
package csdfirsymcmd

import (
	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/tools/checkspass"
)

// Name is the command's name.
const Name = "csdfirsym"

// Summary is the line csdfhelp says the command in.
const Summary = "Annotates a diagram's JSON with what a driver's symmetry reduction renames, as the checks data declares SYMMETRIC."

// NewParseOptionsFunc parses the command's options.
func NewParseOptionsFunc() cli.ParseOptionsFunc[*checkspass.Options] {
	return checkspass.NewGluelessParseOptionsFunc(Name, checkspass.Usage{Head: `Usage: %[1]s [options] CHECKS < DIAGRAM.json > ANNOTATED.json

Reads a diagram, as csdfpromote -format json prints it, on the standard
input, and writes it to the standard output annotated with what the
symmetry reduction of a driver's --symmetry renames a state by, as the
checks data CHECKS declares SYMMETRIC ("annotations": {"csdfirsym":
{"symmetry": {"groups": [[ID, ...], ...], "names": [...], "fields":
[...], "maps": [...]}}}): the IDs of each symmetric type, and the
variables, the fields of an instance and the maps an ID indexes that may
hold one, all read from the declared types. It asks no glue.

The declaration is the user's assertion, which csdfirsym does not judge:
a declaration that is wrong, when anything tells two IDs apart, makes
--symmetry unsound, so run csdflint -checks CHECKS on the diagram before
relying on --symmetry. csdfirsym refuses, with exit 2 and why, only a
declaration that says no groups: SYMMETRIC naming no type, a type TYPES
does not declare, an on_demand_record, a type of values not all strings,
or types overlapping without being the same.

Options:
`, Examples: `Examples:
  $ csdflint -checks checks.json lamps.puml
  $ %[1]s checks.json < lamps.json > annotated.json
  $ csdfiremit -evaluator 'go=csdfglue-go defs.go' -o model annotated.json checks.json
`})
}

// NewMainFunc writes the annotated diagram.
func NewMainFunc() cli.MainFunc[*checkspass.Options] {
	return checkspass.NewGluelessMainFunc(annotated)
}

// annotated is the diagram of in annotated with its symmetry.
func annotated(in checkspass.Input) ([]byte, error) {
	c, err := in.Data.Glue()
	if err != nil {
		return nil, err
	}
	return explore.SymmetryAnnotated(in.Raw, in.Diagram, c)
}
