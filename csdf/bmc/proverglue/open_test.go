package proverglue_test

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/proverglue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
)

func TestOpenRefusesWhatNoGlueStartsWith(t *testing.T) {
	defs := filepath.Join("..", "leanglue", "testdata", "conformance", "CsdfDefs.lean")
	tests := []struct {
		name    string
		prover  target.Name
		defs    []string
		wantErr bool
	}{
		{"a prover without DEFS", target.NameLean, nil, false},
		{"a prover with its DEFS", target.NameLean, []string{defs}, false},
		{"ir-json, which no prover reads", target.NameIRJSON, nil, true},
		{"two DEFS", target.NameLean, []string{defs, defs}, true},
		{"a DEFS of another prover", target.NameIsabelle, []string{defs}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Execute
			_, err := proverglue.Open(tt.prover, tt.defs...)

			// Assert
			if (err != nil) != tt.wantErr {
				t.Errorf("want an error %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestOpenSaysADefsNamedAfterNoTheoryIsADefsError(t *testing.T) {
	// Execute
	_, err := proverglue.Open(target.NameIsabelle, "defs.py")

	// Assert
	var de *proverglue.DefsError
	if !errors.As(err, &de) {
		t.Errorf("want a *DefsError, got %v", err)
	}
}

func TestConventionRefusesWhatNoGlueReads(t *testing.T) {
	tests := []struct {
		name    string
		prover  target.Name
		want    string
		wantErr bool
	}{
		{"isabelle", target.NameIsabelle, "CsdfDefs.thy", false},
		{"lean", target.NameLean, "CsdfDefs.lean", false},
		{"ir-json", target.NameIRJSON, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Execute
			got, err := proverglue.Convention(tt.prover)

			// Assert
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Errorf("want %q (error %v), got %q, %v", tt.want, tt.wantErr, got, err)
			}
		})
	}
}
