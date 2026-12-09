package explore

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core/coretest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

func TestRunStopsAtAValuationAnInputFunctionMayNotReturn(t *testing.T) {
	ints := func(vs ...int64) *[]*value.Value {
		out := make([]*value.Value, len(vs))
		for i, v := range vs {
			out[i] = value.Int(v)
		}
		return &out
	}
	checks := glue.Checks{Types: map[string]glue.Type{"N": {Domain: glue.Domain{Values: ints(0)}}, "Job": {Domain: glue.Domain{Values: ints(1, 2)}}}}
	tests := map[string]struct {
		returned [][]*value.Value
		want     string
	}{
		"a value outside its field's type": {[][]*value.Value{{value.Int(1)}, {value.String("x")}},
			"a --> a : start?job (d.puml:L7): the input function Jobs returned the value 'x' of the field job, which is no value of its type Job; an input function returns values of its fields' types"},
		"another number of values": {[][]*value.Value{{value.Int(1), value.Int(2)}},
			"a --> a : start?job (d.puml:L7): the input function Jobs returned [1, 2], 2 values for the 1 fields job"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			m := loaded(t, inputsDiagram(t, []core.Field{coretest.Recv("job")}, []string{"Job"}, coretest.Inputs("Jobs", []string{"n"}, "job")))
			m.initPost = nil
			side := &fakeSide{inputs: func(string, []*value.Value) [][]*value.Value { return tc.returned }}

			// Execute
			_, err := Run(m, checks, side, Options{MaxStates: report.DefaultMaxStates})

			// Assert
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("Run: got %v, want %q", err, tc.want)
			}
		})
	}
}
