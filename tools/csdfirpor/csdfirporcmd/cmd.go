// Package csdfirporcmd is the command csdfirpor, a pass over CSDF-IR: it
// reads a diagram's JSON on its standard input and writes it annotated
// with the maps whose instances move independently in each control state
// (explore.Independence), which a driver's --por reads.
package csdfirporcmd

import (
	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/tools/checkspass"
)

// Name is the command's name.
const Name = "csdfirpor"

// Summary is the line csdfhelp says the command in.
const Summary = "Annotates a diagram's JSON with the maps whose instances move independently, for a driver's partial-order reduction."

// NewParseOptionsFunc parses the command's options.
func NewParseOptionsFunc() cli.ParseOptionsFunc[*checkspass.Options] {
	return checkspass.NewParseOptionsFunc(Name, checkspass.Usage{Head: `Usage: %[1]s [options] CHECKS < DIAGRAM.json > ANNOTATED.json

Reads a diagram, as csdfpromote -format json prints it, on the standard
input, and writes it to the standard output annotated with what the
partial-order reduction of a driver's --por reads ahead of the walk
("annotations": {"csdfirpor": {"independent": {STATE: {MAP: {EDGE:
FIELD}}}}}): in each control state, the maps whose instances move
independently of everything else, each with the edges, by their index,
that move one instance of it and the received field naming the instance.
A map is independent in a control state when every edge out of it is a
self-loop and none is tau, every edge writing the map moves the instance
at its received field alone and updates no ghost, and no other edge, no
invariant and no ghost update of CHECKS reads the map. The driver groups
a state's transitions by instance and takes those of one alone when none
leads to a state already met; the states and the traces a walk finds are
those of csdfirbmc --por.

What a function the checks data names reads is told by the glue of the
language the diagram records: the one -evaluator gives for it, else
csdfglue-LANG on the PATH; a diagram recording no language takes the one
glue given. Checks data naming an update of a ghost or an invariant with
no such glue is refused with exit 2, and so is a glue given of another
language only.

Options:
`, Examples: `Examples:
  $ %[1]s -evaluator 'go=csdfglue-go defs.go' checks.json < tickets.json > annotated.json
  $ csdfiremit -evaluator 'go=csdfglue-go defs.go' -o model annotated.json checks.json
`})
}

// NewMainFunc writes the annotated diagram.
func NewMainFunc() cli.MainFunc[*checkspass.Options] {
	return checkspass.NewMainFunc(checkspass.OfReads(explore.Independence))
}
