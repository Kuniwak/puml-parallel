package builtins_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/builtins"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

func TestInputsHoldSaysWhetherTheFieldsAreAValuation(t *testing.T) {
	// Setup
	valuations := [][]*value.Value{{value.Int(5), value.Int(0)}, {value.Int(5), value.Int(1)}}
	for name, c := range map[string]struct {
		fields []*value.Value
		want   bool
	}{
		"a valuation":  {[]*value.Value{value.Int(5), value.Int(1)}, true},
		"no valuation": {[]*value.Value{value.Int(5), value.Int(2)}, false},
	} {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := builtins.InputsHold(valuations, c.fields)

			// Verify
			if got != c.want {
				t.Errorf("InputsHold = %v, want %v", got, c.want)
			}
		})
	}
}
