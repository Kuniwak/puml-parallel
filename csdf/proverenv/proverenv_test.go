package proverenv_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/proverenv"
)

func TestRequiredIsWhetherTheVariableNamesTheProverOrAll(t *testing.T) {
	tests := map[string]struct {
		value  string
		prover string
		want   bool
	}{
		"unset":                  {value: "", prover: "lean", want: false},
		"the prover":             {value: "lean", prover: "lean", want: true},
		"another prover":         {value: "isabelle", prover: "lean", want: false},
		"all":                    {value: "all", prover: "lean", want: true},
		"one of a spaced list":   {value: "isabelle, lean", prover: "lean", want: true},
		"a prefix of the prover": {value: "lea", prover: "lean", want: false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			t.Setenv(proverenv.Variable, tt.value)

			// Execute
			got := proverenv.Required(tt.prover)

			// Assert
			if got != tt.want {
				t.Errorf("Required(%q) under %s=%q = %v; want %v", tt.prover, proverenv.Variable, tt.value, got, tt.want)
			}
		})
	}
}
