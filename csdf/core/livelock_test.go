package core_test

import (
	"slices"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

func TestTauPath(t *testing.T) {
	tau := func(src, dst string, line int) core.Edge {
		return core.Edge{Src: src, Dst: dst, Event: core.Event{Channel: core.Tau}, Drawn: []core.Position{{File: "d.puml", Line: line}}}
	}
	d := &core.Diagram{
		States: []string{"a", "b", "c"},
		Init:   "a",
		Edges: []core.Edge{
			tau("a", "b", 1),
			tau("b", "a", 2),
			tau("b", "c", 3),
			tau("c", "a", 4),
			{Src: "a", Dst: "c", Event: core.Event{Channel: "x"}, Drawn: []core.Position{{File: "d.puml", Line: 5}}},
		},
	}
	everyEdge := func(core.Edge) bool { return true }
	cases := map[string]struct {
		from, to string
		keep     func(core.Edge) bool
		want     []string
		wantOK   bool
	}{
		"the shortest path over every tau edge": {
			from: "a", to: "a", keep: everyEdge, want: []string{"a"}, wantOK: true,
		},
		"the path from b back to a takes the first written edge": {
			from: "b", to: "a", keep: everyEdge, want: []string{"b", "a"}, wantOK: true,
		},
		"an edge keep refuses is not taken": {
			from: "b", to: "a", keep: func(e core.Edge) bool { return e.Drawn[0].Line != 2 },
			want: []string{"b", "c", "a"}, wantOK: true,
		},
		"an observable edge is never taken": {
			from: "a", to: "c", keep: func(e core.Edge) bool { return e.Drawn[0].Line != 3 },
			wantOK: false,
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got, ok := d.TauPath(c.from, c.to, c.keep)
			if ok != c.wantOK || !slices.Equal(got, c.want) {
				t.Errorf("TauPath(%q, %q) = %v, %v; want %v, %v", c.from, c.to, got, ok, c.want, c.wantOK)
			}
		})
	}
}
