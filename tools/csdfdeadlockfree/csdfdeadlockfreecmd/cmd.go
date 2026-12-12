// Package csdfdeadlockfreecmd is the command csdfdeadlockfree
// (docs/PROOF_MODEL.md, Tools): it writes the obligation that a diagram is
// deadlock free, as the proof glue of its language states it.
package csdfdeadlockfreecmd

import (
	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/proofmodel"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolobligation"
)

// Name is the command's name.
const Name = "csdfdeadlockfree"

// Summary is the line csdfhelp says the command in.
const Summary = "Writes the obligation that a diagram is deadlock free, as the proof glue of its language states it over the proof model."

const usage = `Writes under -o DIR, a directory new or empty, the obligation that the
diagram, written in the proof glue's language, is deadlock free: every state
it reaches has terminated, an end edge leaving it, or takes a transition,

  csdf_deadlock_free Init T Ends
    = (forall s. reach s --> s in Ends or (exists e s'. (s, e, s') in T))

(docs/PROOF_MODEL.md, Obligations), with the checks data of -checks FILE
(csdf-checks 2), as the proof glue of -prover LANG=CMD answers it: its DEFS
(defs), the model emit writes, and the theorem deadlock_free, left unproved,
in Csdf_Obligation with the file building them (obligation). Nothing is
built. The diagram's markers are read through the glue. A glue that cannot
start, that does not provide proof and emit or that refuses a request,
checks data of another version and a DIR not new or empty exit 2.

Example:
  $ csdfdeadlockfree -prover 'isabelle=csdfglue-isabelle CsdfDefs.thy' -checks checks.json -o obligation a.puml
`

// NewParseOptionsFunc parses the command's options.
func NewParseOptionsFunc() cli.ParseOptionsFunc[*toolobligation.ObligationOptions] {
	return toolobligation.NewParseObligationOptionsFunc(Name, usage)
}

// NewMainFunc writes the obligation.
func NewMainFunc() cli.MainFunc[*toolobligation.ObligationOptions] {
	return toolobligation.NewObligationMainFunc(proofmodel.KindDeadlockFree)
}
