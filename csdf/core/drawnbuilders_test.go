package core

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func at(file string, lines ...int) []Position {
	var out []Position
	for _, l := range lines {
		out = append(out, Position{File: file, Line: l})
	}
	return out
}

func TestMergedIsLeftBeforeRightFirstSeenWithoutDuplicates(t *testing.T) {
	tests := map[string]struct {
		sides [][]Position
		want  []Position
	}{
		"none":             {sides: nil, want: nil},
		"empty sides":      {sides: [][]Position{nil, nil}, want: nil},
		"left then right":  {sides: [][]Position{at("l.puml", 3), at("r.puml", 5)}, want: append(at("l.puml", 3), at("r.puml", 5)...)},
		"a duplicate":      {sides: [][]Position{at("a.puml", 3, 4), at("a.puml", 4, 3, 9)}, want: at("a.puml", 3, 4, 9)},
		"within one side":  {sides: [][]Position{at("a.puml", 7, 7)}, want: at("a.puml", 7)},
		"one file, others": {sides: [][]Position{at("a.puml", 2), at("b.puml", 2)}, want: append(at("a.puml", 2), at("b.puml", 2)...)},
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
	left := &Diagram{States: []string{"a", "b"}, Vars: map[string][]string{}, Init: "a", InitDrawn: at("l.puml", 3),
		Edges: []Edge{{Src: "a", Dst: "b", Event: Event{Channel: "go"}, Drawn: at("l.puml", 4)}, {Src: "a", Dst: "a", Event: Event{Channel: "x"}, Drawn: at("l.puml", 5)}},
		Ends:  []End{{Src: "b", Drawn: at("l.puml", 6)}}}
	right := &Diagram{States: []string{"c"}, Vars: map[string][]string{}, Init: "c", InitDrawn: at("r.puml", 2),
		Edges: []Edge{{Src: "c", Dst: "c", Event: Event{Channel: "go"}, Drawn: at("r.puml", 3)}},
		Ends:  []End{{Src: "c", Drawn: at("r.puml", 4)}}}
	besides := &Diagram{States: []string{"s"}, Vars: map[string][]string{}, Init: "s", InitDrawn: at("e.puml", 2),
		Edges: []Edge{{Src: "s", Dst: "s", Event: Event{Channel: "x"}, Drawn: at("e.puml", 3)}},
		Ends:  []End{{Src: "s", Drawn: at("e.puml", 4)}}}
	tests := map[string]struct {
		build func() (*Diagram, error)
		want  map[string][]Position
	}{
		"a hiding keeps where a hidden edge was drawn": {
			build: func() (*Diagram, error) { return Hide(left, []string{"x"}) },
			want:  map[string][]Position{"[*]": at("l.puml", 3), "a --> b : go": at("l.puml", 4), "a --> a : tau": at("l.puml", 5), "b --> [*]": at("l.puml", 6)},
		},
		"a composition: alone, together, left before right, and its ends": {
			build: func() (*Diagram, error) { return Compose(left, right, []string{"go"}) },
			want: map[string][]Position{
				"[*]":              append(at("l.puml", 3), at("r.puml", 2)...),
				"a_c --> a_c : x":  at("l.puml", 5),
				"a_c --> b_c : go": append(at("l.puml", 4), at("r.puml", 3)...),
				"b_c --> [*]":      append(at("l.puml", 6), at("r.puml", 4)...),
			},
		},
		"an end beside other edges: the tau edge and the end of done both where the end edge was drawn": {
			build: func() (*Diagram, error) { return EndsAlone(besides, "done", "done") },
			want:  map[string][]Position{"[*]": at("e.puml", 2), "s --> s : x": at("e.puml", 3), "s --> done : tau": at("e.puml", 4), "done --> [*]": at("e.puml", 4)},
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
