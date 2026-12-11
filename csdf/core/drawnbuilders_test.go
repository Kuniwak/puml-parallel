package core_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

func TestMergedIsLeftBeforeRightFirstSeenWithoutDuplicates(t *testing.T) {
	tests := map[string]struct {
		sides [][]core.Position
		want  []core.Position
	}{
		"none":             {sides: nil, want: nil},
		"empty sides":      {sides: [][]core.Position{nil, nil}, want: nil},
		"left then right":  {sides: [][]core.Position{[]core.Position{{File: "l.puml", Line: 3}}, []core.Position{{File: "r.puml", Line: 5}}}, want: []core.Position{{File: "l.puml", Line: 3}, {File: "r.puml", Line: 5}}},
		"a duplicate":      {sides: [][]core.Position{[]core.Position{{File: "a.puml", Line: 3}, {File: "a.puml", Line: 4}}, []core.Position{{File: "a.puml", Line: 4}, {File: "a.puml", Line: 3}, {File: "a.puml", Line: 9}}}, want: []core.Position{{File: "a.puml", Line: 3}, {File: "a.puml", Line: 4}, {File: "a.puml", Line: 9}}},
		"within one side":  {sides: [][]core.Position{[]core.Position{{File: "a.puml", Line: 7}, {File: "a.puml", Line: 7}}}, want: []core.Position{{File: "a.puml", Line: 7}}},
		"one file, others": {sides: [][]core.Position{[]core.Position{{File: "a.puml", Line: 2}}, []core.Position{{File: "b.puml", Line: 2}}}, want: []core.Position{{File: "a.puml", Line: 2}, {File: "b.puml", Line: 2}}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := core.Merged(tt.sides...)

			// Assert
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
		})
	}
}

// drawnOf is where each edge of d was drawn, by "src --> dst : label", and
// each end, by "src --> [*]", and the start edge, by "[*]".
func drawnOf(d *core.Diagram) map[string][]core.Position {
	out := map[string][]core.Position{"[*]": d.InitDrawn}
	for _, e := range d.Edges {
		out[e.Src+" --> "+e.Dst+" : "+e.Event.Label()] = e.Drawn
	}
	for _, e := range d.Ends {
		out[e.Src+" --> [*]"] = e.Drawn
	}
	return out
}

func TestTheBuildersWriteWhereEachEdgeWasDrawn(t *testing.T) {
	left := &core.Diagram{States: []string{"a", "b"}, Vars: map[string][]string{}, Init: "a", InitDrawn: []core.Position{{File: "l.puml", Line: 3}},
		Edges: []core.Edge{{Src: "a", Dst: "b", Event: core.Event{Channel: "go"}, Drawn: []core.Position{{File: "l.puml", Line: 4}}}, {Src: "a", Dst: "a", Event: core.Event{Channel: "x"}, Drawn: []core.Position{{File: "l.puml", Line: 5}}}},
		Ends:  []core.End{{Src: "b", Drawn: []core.Position{{File: "l.puml", Line: 6}}}}}
	right := &core.Diagram{States: []string{"c"}, Vars: map[string][]string{}, Init: "c", InitDrawn: []core.Position{{File: "r.puml", Line: 2}},
		Edges: []core.Edge{{Src: "c", Dst: "c", Event: core.Event{Channel: "go"}, Drawn: []core.Position{{File: "r.puml", Line: 3}}}},
		Ends:  []core.End{{Src: "c", Drawn: []core.Position{{File: "r.puml", Line: 4}}}}}
	besides := &core.Diagram{States: []string{"s"}, Vars: map[string][]string{}, Init: "s", InitDrawn: []core.Position{{File: "e.puml", Line: 2}},
		Edges: []core.Edge{{Src: "s", Dst: "s", Event: core.Event{Channel: "x"}, Drawn: []core.Position{{File: "e.puml", Line: 3}}}},
		Ends:  []core.End{{Src: "s", Drawn: []core.Position{{File: "e.puml", Line: 4}}}}}
	tests := map[string]struct {
		build func() (*core.Diagram, error)
		want  map[string][]core.Position
	}{
		"a hiding keeps where a hidden edge was drawn": {
			build: func() (*core.Diagram, error) { return core.Hide(left, []string{"x"}) },
			want:  map[string][]core.Position{"[*]": []core.Position{{File: "l.puml", Line: 3}}, "a --> b : go": []core.Position{{File: "l.puml", Line: 4}}, "a --> a : tau": []core.Position{{File: "l.puml", Line: 5}}, "b --> [*]": []core.Position{{File: "l.puml", Line: 6}}},
		},
		"a composition: alone, together, left before right, and its ends": {
			build: func() (*core.Diagram, error) { return core.Compose(left, right, []string{"go"}) },
			want: map[string][]core.Position{
				"[*]":              []core.Position{{File: "l.puml", Line: 3}, {File: "r.puml", Line: 2}},
				"a_c --> a_c : x":  []core.Position{{File: "l.puml", Line: 5}},
				"a_c --> b_c : go": []core.Position{{File: "l.puml", Line: 4}, {File: "r.puml", Line: 3}},
				"b_c --> [*]":      []core.Position{{File: "l.puml", Line: 6}, {File: "r.puml", Line: 4}},
			},
		},
		"an end beside other edges: the tau edge and the end of done both where the end edge was drawn": {
			build: func() (*core.Diagram, error) { return core.EndsAlone(besides, "done", "done") },
			want:  map[string][]core.Position{"[*]": []core.Position{{File: "e.puml", Line: 2}}, "s --> s : x": []core.Position{{File: "e.puml", Line: 3}}, "s --> done : tau": []core.Position{{File: "e.puml", Line: 4}}, "done --> [*]": []core.Position{{File: "e.puml", Line: 4}}},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			d, err := tt.build()

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, drawnOf(d)); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
		})
	}
}
