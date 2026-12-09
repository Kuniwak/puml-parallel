package compexpr

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestEveryEventSaysTheRefersThatTakePartInEveryEventOnAChannel(t *testing.T) {
	// a.puml and b.puml use c; idle.puml does not.
	uses := func(r *ReferExpr) bool { return r.Path != "idle.puml" }
	cases := map[string]struct {
		tree     string
		want     []string
		wantUses bool
	}{
		"a REFER using c takes part in each of its events": {
			tree: `{"op": "REFER", "path": "a.puml"}`, want: []string{"a.puml"}, wantUses: true,
		},
		"every side of a parallel synchronised on c, even one that never offers it": {
			tree: `{"op": "INTERFACE_PARALLEL", "sync": ["c"], "procs": [{"op": "REFER", "path": "a.puml"}, {"op": "REFER", "path": "idle.puml"}]}`,
			want: []string{"a.puml", "idle.puml"}, wantUses: true,
		},
		"the one side using c of a parallel not synchronised on it": {
			tree: `{"op": "INTERFACE_PARALLEL", "sync": [], "procs": [{"op": "REFER", "path": "a.puml"}, {"op": "REFER", "path": "idle.puml"}]}`,
			want: []string{"a.puml"}, wantUses: true,
		},
		"none of two sides that interleave on c": {
			tree: `{"op": "INTERFACE_PARALLEL", "sync": [], "procs": [{"op": "REFER", "path": "a.puml"}, {"op": "REFER", "path": "b.puml"}]}`,
			want: nil, wantUses: true,
		},
		"none under a hiding of c, which does no event on it": {
			tree: `{"op": "HIDE", "channels": ["c"], "proc": {"op": "REFER", "path": "a.puml"}}`,
			want: nil, wantUses: false,
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			expr, err := ParseExpr(strings.NewReader(c.tree))
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			every, used := EveryEvent(expr, "c", uses)

			// Assert
			var paths []string
			for _, r := range every {
				paths = append(paths, r.Path)
			}
			slices.Sort(paths)
			if diff := cmp.Diff(c.want, paths); diff != "" || used != c.wantUses {
				t.Errorf("uses = %v, want %v; paths (-want +got):\n%s", used, c.wantUses, diff)
			}
		})
	}
}
