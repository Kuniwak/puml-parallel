package core

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestMergedIsLeftBeforeRightFirstSeenWithoutDuplicates(t *testing.T) {
	tests := map[string]struct {
		sides [][]Position
		want  []Position
	}{
		"none":             {sides: nil, want: nil},
		"empty sides":      {sides: [][]Position{nil, nil}, want: nil},
		"left then right":  {sides: [][]Position{[]Position{{File: "l.puml", Line: 3}}, []Position{{File: "r.puml", Line: 5}}}, want: []Position{{File: "l.puml", Line: 3}, {File: "r.puml", Line: 5}}},
		"a duplicate":      {sides: [][]Position{[]Position{{File: "a.puml", Line: 3}, {File: "a.puml", Line: 4}}, []Position{{File: "a.puml", Line: 4}, {File: "a.puml", Line: 3}, {File: "a.puml", Line: 9}}}, want: []Position{{File: "a.puml", Line: 3}, {File: "a.puml", Line: 4}, {File: "a.puml", Line: 9}}},
		"within one side":  {sides: [][]Position{[]Position{{File: "a.puml", Line: 7}, {File: "a.puml", Line: 7}}}, want: []Position{{File: "a.puml", Line: 7}}},
		"one file, others": {sides: [][]Position{[]Position{{File: "a.puml", Line: 2}}, []Position{{File: "b.puml", Line: 2}}}, want: []Position{{File: "a.puml", Line: 2}, {File: "b.puml", Line: 2}}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := Merged(tt.sides...)

			// Assert
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
		})
	}
}

// drawnOf is where each edge of d was drawn, by "src --> dst : label", and
// each end, by "src --> [*]", and the start edge, by "[*]".
func drawnOf(d *Diagram) map[string][]Position {
	out := map[string][]Position{"[*]": d.InitDrawn}
	for _, e := range d.Edges {
		out[e.Src+" --> "+e.Dst+" : "+e.Event.Label()] = e.Drawn
	}
	for _, e := range d.Ends {
		out[e.Src+" --> [*]"] = e.Drawn
	}
	return out
}

func TestTheBuildersWriteWhereEachEdgeWasDrawn(t *testing.T) {
	left := &Diagram{States: []string{"a", "b"}, Vars: map[string][]string{}, Init: "a", InitDrawn: []Position{{File: "l.puml", Line: 3}},
		Edges: []Edge{{Src: "a", Dst: "b", Event: Event{Channel: "go"}, Drawn: []Position{{File: "l.puml", Line: 4}}}, {Src: "a", Dst: "a", Event: Event{Channel: "x"}, Drawn: []Position{{File: "l.puml", Line: 5}}}},
		Ends:  []End{{Src: "b", Drawn: []Position{{File: "l.puml", Line: 6}}}}}
	right := &Diagram{States: []string{"c"}, Vars: map[string][]string{}, Init: "c", InitDrawn: []Position{{File: "r.puml", Line: 2}},
		Edges: []Edge{{Src: "c", Dst: "c", Event: Event{Channel: "go"}, Drawn: []Position{{File: "r.puml", Line: 3}}}},
		Ends:  []End{{Src: "c", Drawn: []Position{{File: "r.puml", Line: 4}}}}}
	besides := &Diagram{States: []string{"s"}, Vars: map[string][]string{}, Init: "s", InitDrawn: []Position{{File: "e.puml", Line: 2}},
		Edges: []Edge{{Src: "s", Dst: "s", Event: Event{Channel: "x"}, Drawn: []Position{{File: "e.puml", Line: 3}}}},
		Ends:  []End{{Src: "s", Drawn: []Position{{File: "e.puml", Line: 4}}}}}
	tests := map[string]struct {
		build func() (*Diagram, error)
		want  map[string][]Position
	}{
		"a hiding keeps where a hidden edge was drawn": {
			build: func() (*Diagram, error) { return Hide(left, []string{"x"}) },
			want:  map[string][]Position{"[*]": []Position{{File: "l.puml", Line: 3}}, "a --> b : go": []Position{{File: "l.puml", Line: 4}}, "a --> a : tau": []Position{{File: "l.puml", Line: 5}}, "b --> [*]": []Position{{File: "l.puml", Line: 6}}},
		},
		"a composition: alone, together, left before right, and its ends": {
			build: func() (*Diagram, error) { return Compose(left, right, []string{"go"}) },
			want: map[string][]Position{
				"[*]":              []Position{{File: "l.puml", Line: 3}, {File: "r.puml", Line: 2}},
				"a_c --> a_c : x":  []Position{{File: "l.puml", Line: 5}},
				"a_c --> b_c : go": []Position{{File: "l.puml", Line: 4}, {File: "r.puml", Line: 3}},
				"b_c --> [*]":      []Position{{File: "l.puml", Line: 6}, {File: "r.puml", Line: 4}},
			},
		},
		"an end beside other edges: the tau edge and the end of done both where the end edge was drawn": {
			build: func() (*Diagram, error) { return EndsAlone(besides, "done", "done") },
			want:  map[string][]Position{"[*]": []Position{{File: "e.puml", Line: 2}}, "s --> s : x": []Position{{File: "e.puml", Line: 3}}, "s --> done : tau": []Position{{File: "e.puml", Line: 4}}, "done --> [*]": []Position{{File: "e.puml", Line: 4}}},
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
