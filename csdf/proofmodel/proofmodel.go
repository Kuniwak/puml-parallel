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
)

// Prover is the name of a prover of a proof glue, as a diagram records
// its language.
type Prover string

// The provers of a proof glue.
const (
	ProverIsabelle Prover = "isabelle"
	ProverLean     Prover = "lean"
)

//go:embed Csdf_Model.thy
var isabelleText string

//go:embed CsdfModel.lean
var leanText string

// LeanValueModule is the name of the Lean base module of values, which
// DEFS, the model and the obligations import.
const LeanValueModule = "CsdfValue"

// LeanModelModule is the name of the Lean base library of the model,
// which the model and the obligations import.
const LeanModelModule = "CsdfModel"

// leanValueText is the Lean base module of values, CsdfValue.lean: the
// modules of Mathlib the model of the builtins rests on, each the narrowest
// that defines what it uses; Val, the type of every value, a float as pure
// data in its canonical form, inhabited so that a function into Val may be
// declared opaque; and what a map is, a list of its entries of distinct
// keys sorted in a linear order of every value, with csdf_map_ext, that two
// maps holding the same entries are one. The Lean glue reads the file too
// (csdf/glue/lean).
//
//go:embed CsdfValue.lean
var leanValueText string

// LeanValue is the text of the Lean base module of values.
func LeanValue() string { return leanValueText }

// Library is the base library of prover by file name: the base theory of
// values it imports, and the theory of the model. A prover of no proof
// glue is an error.
func Library(prover Prover) (map[string]string, error) {
	switch prover {
	case ProverIsabelle:
		return map[string]string{isabelle.BaseTheory + ".thy": isabelle.Base(), "Csdf_Model.thy": isabelleText}, nil
	case ProverLean:
		return map[string]string{LeanValueModule + ".lean": leanValueText, LeanModelModule + ".lean": leanText}, nil
	}
	return nil, fmt.Errorf("proofmodel.Library: no proof glue of %q", prover)
}
