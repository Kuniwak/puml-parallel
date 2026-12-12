// Package csdfinvariantcmd is the command csdfinvariant
// (docs/PROOF_MODEL.md, Tools): it writes the obligations that a diagram
// keeps the invariants of its checks data, as the proof glue of its
// language states them.
package csdfinvariantcmd

import (
	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/proofmodel"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolobligation"
)

// Name is the command's name.
const Name = "csdfinvariant"

// Summary is the line csdfhelp says the command in.
const Summary = "Writes the obligations that a diagram keeps the invariants of its checks data, as the proof glue of its language states them over the proof model."

const usage = `Writes under -o DIR, a directory new or empty, the obligations that the
diagram, written in the proof glue's language, keeps each invariant of the
checks data of -checks FILE (csdf-checks 2): every state it reaches holds
it,

  csdf_invariant Init T Inv = (forall s. reach s --> Inv s)

(docs/PROOF_MODEL.md, Obligations), Inv the function of DEFS the invariant's
"holds" names, of a state. The proof glue of -prover LANG=CMD answers them:
its DEFS (defs), the model emit writes, and the theorems invariant_0,
invariant_1, ..., in the order of the invariants, left unproved, in
Csdf_Obligation with the file building them (obligation). Nothing is built.
The diagram's markers are read through the glue. Checks data of no
invariant, a glue that cannot start, that does not provide proof and emit
or that refuses a request, checks data of another version and a DIR not new
or empty exit 2.

Example:
  $ csdfinvariant -prover 'isabelle=csdfglue-isabelle CsdfDefs.thy' -checks checks.json -o obligation a.puml
`

// NewParseOptionsFunc parses the command's options.
func NewParseOptionsFunc() cli.ParseOptionsFunc[*toolobligation.ObligationOptions] {
	return toolobligation.NewParseObligationOptionsFunc(Name, usage)
}

// NewMainFunc writes the obligations.
func NewMainFunc() cli.MainFunc[*toolobligation.ObligationOptions] {
	return toolobligation.NewObligationMainFunc(proofmodel.KindInvariant)
}
