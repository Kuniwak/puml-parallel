package por

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/google/go-cmp/cmp"
)

// open is the control state of the tickets, whose instances FILE (edge 0)
// and CLOSE (edge 1) move by their field id, and NOTE (edge 2) does not.
var (
	edges = []model.Edge{
		{Channel: "FILE", Fields: []model.Field{{Name: "id"}}},
		{Channel: "CLOSE", Fields: []model.Field{{Name: "id"}}},
		{Channel: "NOTE", Fields: []model.Field{{Name: "n"}}},
	}
	independent = core.Independence{"open": {"tickets": {0: "id", 1: "id"}}}
)

func at(n int64) model.State {
	return model.State{Control: "open", Values: []*value.Value{value.Int(n)}}
}

func step(edge int, field int64, next int64) model.Labelled {
	return model.Labelled{Transition: model.Transition{Event: edges[edge].Channel, Next: at(next)}, Edge: edge, Values: []*value.Value{value.Int(field)}}
}

func events(ts []model.Labelled) []string {
	var out []string
	for _, t := range ts {
		out = append(out, t.Event+"@"+t.Next.Values[0].String())
	}
	return out
}

func TestAmpleIsTheTransitionsOfOneInstanceLeadingToNoStateMet(t *testing.T) {
	ts := []model.Labelled{step(0, 1, 10), step(0, 2, 20), step(1, 1, 11), step(2, 9, 99)}
	tests := map[string]struct {
		control string
		met     []int64
		want    []string
	}{
		"the smallest group of an instance, the first met among equals": {control: "open",
			want: []string{"FILE@20"}},
		"the next when one leads to a state met": {control: "open", met: []int64{20},
			want: []string{"FILE@10", "CLOSE@11"}},
		"every transition when each group leads to a state met": {control: "open", met: []int64{20, 11},
			want: []string{"FILE@10", "FILE@20", "CLOSE@11", "NOTE@99"}},
		"every transition at a state of no independent map": {control: "closed",
			want: []string{"FILE@10", "FILE@20", "CLOSE@11", "NOTE@99"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			s := at(0)
			s.Control = tc.control
			met := func(x model.State) bool {
				for _, n := range tc.met {
					if x.Key().Equal(at(n).Key()) {
						return true
					}
				}
				return false
			}

			// Execute
			got := Ample(independent, edges)(s, ts, met)

			// Verify
			if diff := cmp.Diff(tc.want, events(got)); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
		})
	}
}
