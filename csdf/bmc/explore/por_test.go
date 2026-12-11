package explore

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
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
		checks protocol.Checks
		want   map[string]map[string]string
	}{
		"nothing reads the tickets": {want: map[string]map[string]string{
			"tickets": {"FILE": "id", "RETRY": "id", "CLOSE": "id"},
		}},
		"an invariant reads the tickets": {checks: protocol.Checks{Invariants: []protocol.Invariant{{Name: "i", Reads: reads("tickets")}}},
			want: map[string]map[string]string{}},
		"a ghost updated on FILE": {checks: protocol.Checks{Ghosts: []protocol.Ghost{{Name: "g", Updates: map[string]*[]string{"FILE": reads()}}}},
			want: map[string]map[string]string{}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			m := loadTestdata(t, "TICKETS")
			po, err := newPartialOrder(m, tc.checks)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			got := map[string]map[string]string{}
			for x, keys := range po.independent["open"] {
				got[x] = movedBy(m, keys)
			}

			// Assert
			if d := cmp.Diff(tc.want, got); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}
