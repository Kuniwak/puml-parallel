// Package csdfirconecmd is the command csdfircone, a pass over CSDF-IR: it
// reads a diagram's JSON on its standard input and writes it without the
// state variables outside the cone of influence of the checks data
// (explore.Coned), annotated with them.
package csdfirconecmd

import (
	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/tools/checkspass"
)

// Name is the command's name.
const Name = "csdfircone"

// Summary is the line csdfhelp says the command in.
const Summary = "Removes from a diagram's JSON the state variables outside the cone of influence of the checks data, annotating it with them."

// NewParseOptionsFunc parses the command's options.
func NewParseOptionsFunc() cli.ParseOptionsFunc[*checkspass.Options] {
	return checkspass.NewParseOptionsFunc(Name, checkspass.Usage{Head: `Usage: %s [options] CHECKS < DIAGRAM.json > CONED.json

Reads a diagram, as csdfpromote -format json prints it, on the standard
input, and writes it to the standard output without the state variables
outside the cone of influence of the checks data CHECKS: those whose
values decide, along no path, whether a step can be taken, what it leads
to in the others, or what an invariant or a ghost update reads. Each is
removed from the states holding it, with the conjuncts of the posts
giving it one value (an equality to a term, a frame, an update), and the
diagram is annotated with them ("annotations": {"csdfircone": {"removed":
[...]}}), which csdfirbmc and the drivers of emitted models report, so a
reader tells a variable not in the model from one absent. The states and
the traces a walk finds are those of csdfirbmc --cone.

What a function the checks data names reads is told by the glue of the
language the diagram records: the one -evaluator gives for it, else
csdfglue-LANG on the PATH; a diagram recording no language takes the one
glue given. Checks data naming an update of a ghost or an invariant with
no such glue is refused with exit 2, and so are a glue given of another
language only, a property reading any name, and a post giving a removed
variable otherwise than by one value.

Options:
`, Examples: `Examples:
  $ %[1]s -evaluator 'go=csdfglue-go defs.go' checks.json < printer.json > coned.json
  $ csdfiremit -evaluator 'go=csdfglue-go defs.go' -o model coned.json checks.json
`})
}

// NewMainFunc writes the coned diagram.
func NewMainFunc() cli.MainFunc[*checkspass.Options] {
	return checkspass.NewMainFunc(checkspass.OfReads(explore.Coned))
}
