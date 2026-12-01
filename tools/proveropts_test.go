package tools_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v11/csdf/obligationir/target"
	"github.com/Kuniwak/puml-parallel/v11/tools"
)

func TestValidateProverOptionsRefusesWhatNoToolRunsWith(t *testing.T) {
	type testCase struct {
		Options  tools.ProverOptions
		Target   target.Name
		WantSaid string
	}
	testCases := map[string]testCase{
		"no glue":                 {Target: target.NameIRJSON},
		"a glue for isabelle":     {Options: tools.ProverOptions{Line: "g"}, Target: target.NameIsabelle},
		"a module for lean":       {Options: tools.ProverOptions{Module: "m", Python: "p"}, Target: target.NameLean},
		"both forms":              {Options: tools.ProverOptions{Line: "g", Module: "m"}, Target: target.NameLean, WantSaid: "not both"},
		"python without a module": {Options: tools.ProverOptions{Line: "g", Python: "p"}, Target: target.NameLean, WantSaid: "-python names the interpreter"},
		"a glue for ir-json":      {Options: tools.ProverOptions{Module: "m"}, Target: target.NameIRJSON, WantSaid: "need -target isabelle or lean"},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			err := tools.ValidateProverOptions(tc.Options, tc.Target)

			// Assert
			if tc.WantSaid == "" {
				if err != nil {
					t.Errorf("want nil, got %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.WantSaid) {
				t.Errorf("want an error holding %q, got %v", tc.WantSaid, err)
			}
		})
	}
}
