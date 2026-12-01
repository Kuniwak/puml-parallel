package explore

import (
	"errors"
	"testing"

	"github.com/Kuniwak/puml-parallel/v10/csdf/glue"
	"github.com/google/go-cmp/cmp"
)

// movedBy is, for the edges of m by their event, the key field that moves
// each.
func movedBy(m *Model, keys map[int]string) map[string]string {
	out := map[string]string{}
	for i, k := range keys {
		out[m.edges[i].channel] = k
	}
	return out
}

func TestIndependentAtIsTheMapsWhoseInstancesMoveAlone(t *testing.T) {
	tests := map[string]struct {
		checks glue.Checks
		want   map[string]map[string]string
	}{
		"nothing reads the tickets": {want: map[string]map[string]string{
			"tickets": {"FILE": "id", "RETRY": "id", "CLOSE": "id"},
		}},
		"an invariant reads the tickets": {checks: glue.Checks{Invariants: []glue.Invariant{{Name: "i", Reads: reads("tickets")}}},
			want: map[string]map[string]string{}},
		"a ghost updated on FILE": {checks: glue.Checks{Ghosts: []glue.Ghost{{Name: "g", Updates: map[string]*[]string{"FILE": reads()}}}},
			want: map[string]map[string]string{}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			m := loadTestdata(t, "TICKETS")
			updated := map[string]bool{}
			for _, g := range tc.checks.Ghosts {
				for e := range g.Updates {
					updated[e] = true
				}
			}
			po, err := newPartialOrder(m, tc.checks, updated)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			got := map[string]map[string]string{}
			for x, keys := range po.independentAt("open") {
				got[x] = movedBy(m, keys)
			}

			// Assert
			if d := cmp.Diff(tc.want, got); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

func TestNewPartialOrderRefusesAPropertyThatReadsAnyName(t *testing.T) {
	_, err := newPartialOrder(loadTestdata(t, "TICKETS"), glue.Checks{Invariants: []glue.Invariant{{Name: "i"}}}, nil)
	var unknown *UnknownReadsError
	if !errors.As(err, &unknown) {
		t.Errorf("got %v, want an UnknownReadsError", err)
	}
}
