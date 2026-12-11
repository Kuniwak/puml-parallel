package proofmodel_test

import (
	"slices"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
	"github.com/Kuniwak/puml-parallel/v14/csdf/proofmodel"
)

func TestLibraryIsTheBaseTheoryAndTheModelOfEachProver(t *testing.T) {
	tests := map[target.Name][]string{
		target.NameIsabelle: {"Csdf_Model.thy", "Csdf_Value.thy"},
		target.NameLean:     {"CsdfModel.lean", "CsdfValue.lean"},
	}
	for prover, want := range tests {
		t.Run(string(prover), func(t *testing.T) {
			// Execute
			files, err := proofmodel.Library(prover)

			// Assert
			if err != nil {
				t.Fatalf("Library(%s) error = %v", prover, err)
			}
			var got []string
			for name := range files {
				got = append(got, name)
			}
			slices.Sort(got)
			if !slices.Equal(got, want) {
				t.Errorf("Library(%s) files = %v; want %v", prover, got, want)
			}
		})
	}
}

func TestLibraryRefusesAProverOfNoProofGlue(t *testing.T) {
	// Execute
	_, err := proofmodel.Library("coq")

	// Assert
	if err == nil {
		t.Error("Library(coq) error = nil; want an error")
	}
}
