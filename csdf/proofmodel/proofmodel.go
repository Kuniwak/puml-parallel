// Package proofmodel is the base library of the proof glues
// (docs/PROOF_MODEL.md, The model): per prover, the generic state and event
// of a model and reach, the inductive closure of its transitions from its
// initial states, the same for every diagram. A model a proof glue emits
// is written in its vocabulary.
package proofmodel

import (
	_ "embed"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/isabelle"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/lean"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
)

//go:embed Csdf_Model.thy
var isabelleText string

//go:embed CsdfModel.lean
var leanText string

// Library is the base library of prover by file name: the base theory of
// values it imports, and the theory of the model. A prover of no proof
// glue is an error.
func Library(prover target.Name) (map[string]string, error) {
	switch prover {
	case target.NameIsabelle:
		return map[string]string{isabelle.BaseTheory + ".thy": isabelle.Base(), "Csdf_Model.thy": isabelleText}, nil
	case target.NameLean:
		return map[string]string{lean.BaseModule + ".lean": lean.Base(), "CsdfModel.lean": leanText}, nil
	}
	return nil, fmt.Errorf("proofmodel.Library: no proof glue of %q", prover)
}
