package core_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
)

// chain is a --x--> b --y--> c --z--> d, starting at a.
func chain() *core.Diagram {
	return &core.Diagram{
		States: []string{"a", "b", "c", "d"},
		Init:   "a",
		Edges: []core.Edge{
			{Src: "a", Dst: "b", Event: core.Event{Channel: "x"}},
			{Src: "b", Dst: "c", Event: core.Event{Channel: "y"}},
			{Src: "c", Dst: "d", Event: core.Event{Channel: "z"}},
		},
	}
}

// decoratedChain is chain with labels, variables, channels, end edges and
// an assumption.
func decoratedChain() *core.Diagram {
	d := chain()
	d.Labels = map[string]string{"b": "Bee", "d": "Dee"}
	d.Vars = map[string][]string{"b": {"n"}, "d": {"m"}}
	d.Channels = map[string][]types.Type{"x": nil, "y": nil, "z": nil}
	d.Ends = []core.End{{Src: "b"}, {Src: "d"}}
	d.Assumes = []core.Assumption{{ID: "fair", Text: "fairness"}}
	return d
}

func TestSlice(t *testing.T) {
	x, y, z := chain().Edges[0], chain().Edges[1], chain().Edges[2]
	redrawn := func(e core.Edge, src, dst string) core.Edge {
		e.Src, e.Dst = src, dst
		return e
	}
	cases := map[string]struct {
		d               *core.Diagram
		states          []string
		context         int
		want            *core.Diagram
		wantCut         []core.Edge
		wantOutside     []core.Placeholder
		wantOutsideInit string
	}{
		"context 0 keeps only the given state and cuts the edges at it (lower boundary value)": {
			d: chain(), states: []string{"b"}, context: 0,
			want:            &core.Diagram{States: []string{"b"}},
			wantCut:         []core.Edge{redrawn(x, "a_cut", "b"), redrawn(y, "b", "c_cut")},
			wantOutside:     []core.Placeholder{{ID: "a_cut", Label: "a …"}, {ID: "c_cut", Label: "c …"}},
			wantOutsideInit: "a_cut",
		},
		"context 1 follows edges both ways (representative value)": {
			d: chain(), states: []string{"c"}, context: 1,
			want:            &core.Diagram{States: []string{"b", "c", "d"}, Edges: []core.Edge{y, z}},
			wantCut:         []core.Edge{redrawn(x, "a_cut", "b")},
			wantOutside:     []core.Placeholder{{ID: "a_cut", Label: "a …"}},
			wantOutsideInit: "a_cut",
		},
		"a placeholder's ID collides with no name of the diagram": {
			d: &core.Diagram{
				States: []string{"a", "a_cut"},
				Init:   "a_cut",
				Edges:  []core.Edge{{Src: "a_cut", Dst: "a", Event: core.Event{Channel: "w"}}},
			},
			states: []string{"a"}, context: 0,
			want:            &core.Diagram{States: []string{"a"}},
			wantCut:         []core.Edge{{Src: "a_cut_cut_cut", Dst: "a", Event: core.Event{Channel: "w"}}},
			wantOutside:     []core.Placeholder{{ID: "a_cut_cut_cut", Label: "a_cut …"}},
			wantOutsideInit: "a_cut_cut_cut",
		},
		"two given states join their neighbourhoods": {
			d: chain(), states: []string{"a", "d"}, context: 1,
			want: &core.Diagram{States: []string{"a", "b", "c", "d"}, Init: "a", Edges: []core.Edge{x, y, z}},
		},
		"what the kept states and edges need is kept": {
			d: decoratedChain(), states: []string{"b"}, context: 1,
			want: &core.Diagram{
				States:   []string{"a", "b", "c"},
				Labels:   map[string]string{"b": "Bee"},
				Vars:     map[string][]string{"b": {"n"}},
				Channels: map[string][]types.Type{"x": nil, "y": nil},
				Init:     "a",
				Edges:    []core.Edge{x, y},
				Ends:     []core.End{{Src: "b"}},
				Assumes:  []core.Assumption{{ID: "fair", Text: "fairness"}},
			},
			wantCut:     []core.Edge{redrawn(z, "c", "d_cut")},
			wantOutside: []core.Placeholder{{ID: "d_cut", Label: "Dee …"}},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := c.d

			// Execute
			got, err := core.Slice(d, c.states, c.context)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(c.want, got.Diagram); diff != "" {
				t.Errorf("Diagram (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(c.wantCut, got.Cut); diff != "" {
				t.Errorf("Cut (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(c.wantOutside, got.Outside); diff != "" {
				t.Errorf("Outside (-want +got):\n%s", diff)
			}
			if got.OutsideInit != c.wantOutsideInit {
				t.Errorf("OutsideInit: want %q, got %q", c.wantOutsideInit, got.OutsideInit)
			}
		})
	}
}

// TestSliceKeeps slices what the diagram holds beside its states: the
// language, the post mode, and the families with the blocks and the local
// labels of the states it keeps.
func TestSliceKeeps(t *testing.T) {
	cases := []struct {
		name  string
		amend func(d *core.Diagram)
		keep  []string
		depth int
		want  any
		got   func(s *core.Sliced) any
	}{
		{
			name:  "the language",
			amend: func(d *core.Diagram) { d.Language = &core.Language{Name: "go", Version: "2"} },
			keep:  []string{"b"},
			want:  &core.Language{Name: "go", Version: "2"},
			got:   func(s *core.Sliced) any { return s.Diagram.Language },
		},
		{
			name:  "the post mode",
			amend: func(d *core.Diagram) { d.PostMode = core.PostModePredicate },
			keep:  []string{"b"},
			want:  core.PostModePredicate,
			got:   func(s *core.Sliced) any { return s.Diagram.PostMode },
		},
		{
			name: "the families with the blocks of the states it keeps",
			amend: func(d *core.Diagram) {
				d.Families = []core.FamilyStates{{Map: "xs", Init: "n", States: []string{"n"}, Blocks: map[string]string{"a": "aXs", "d": "dXs"}}}
			},
			keep:  []string{"a"},
			depth: 1,
			want:  []core.FamilyStates{{Map: "xs", Init: "n", States: []string{"n"}, Vars: map[string][]string{}, Blocks: map[string]string{"a": "aXs"}}},
			got:   func(s *core.Sliced) any { return s.Diagram.Families },
		},
		{
			name: "the labels of the local states",
			amend: func(d *core.Diagram) {
				d.Families = []core.FamilyStates{{Map: "xs", Init: "n", States: []string{"n"}, Labels: map[string]string{"n": "なし"}, Blocks: map[string]string{"a": "aXs"}}}
			},
			keep:  []string{"a"},
			depth: 1,
			want:  map[string]string{"n": "なし"},
			got:   func(s *core.Sliced) any { return s.Diagram.Families[0].Labels },
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			d := chain()
			c.amend(d)

			// Execute
			got, err := core.Slice(d, c.keep, c.depth)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(c.want, c.got(got)); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
		})
	}
}

func TestSliceRefusesAnUnknownState(t *testing.T) {
	// Setup
	d := chain()

	// Execute
	_, err := core.Slice(d, []string{"b", "nowhere"}, 1)

	// Assert
	if err == nil || err.Error() != `core.Slice: unknown state "nowhere"` {
		t.Errorf("want the unknown state named, got %v", err)
	}
}
