package por

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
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
			met := func(x model.State) (bool, error) {
				for _, n := range tc.met {
					if x.Key().Equal(at(n).Key()) {
						return true, nil
					}
				}
				return false, nil
			}

			// Execute
			reduce, err := Ample(independent, edges)
			if err != nil {
				t.Fatal(err)
			}
			got, err := reduce(s, ts, met)

			// Verify
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.want, events(got)); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
		})
	}
}

func TestAmpleRefusesAnIndependenceNotOfTheEdges(t *testing.T) {
	tests := map[string]struct {
		independent core.Independence
		want        string
	}{
		"an edge out of range":   {independent: core.Independence{"open": {"tickets": {7: "id"}}}, want: "the edge 7 of tickets at open is not among the 3 edges"},
		"a field not of an edge": {independent: core.Independence{"open": {"tickets": {2: "id"}}}, want: "the edge 2 (NOTE) of tickets at open has no field id"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := Ample(tc.independent, edges)

			// Verify
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestGroupsAreTheTransitionsByTheInstanceTheyMoveInTheOrderMet(t *testing.T) {
	// Setup
	ts := []model.Labelled{step(0, 2, 20), step(2, 9, 99), step(0, 1, 10), step(1, 2, 21)}

	// Execute
	groups := Groups(independent["open"], edges, ts)

	// Verify
	var got [][]string
	for _, g := range groups {
		got = append(got, append([]string{g.Map + "[" + g.Key.String() + "]"}, events(g.Transitions)...))
	}
	want := [][]string{{"tickets[2]", "FILE@20", "CLOSE@21"}, {"tickets[1]", "FILE@10"}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
}
