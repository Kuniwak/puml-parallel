package core_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

func edgeOn(t *testing.T, src, dst, label string) core.Edge {
	t.Helper()
	e, err := core.ParseEvent(label)
	if err != nil {
		t.Fatal(err)
	}
	return core.Edge{Src: src, Dst: dst, Event: e}
}

func TestEventOfShape(t *testing.T) {
	type testCase struct {
		Diagram func(t *testing.T) *core.Diagram
		Shape   string
		Want    string
	}

	testCases := map[string]testCase{
		"named after the first edge of the shape (representative value)": {
			Diagram: func(t *testing.T) *core.Diagram {
				return &core.Diagram{States: []string{"s"}, Init: "s", Edges: []core.Edge{edgeOn(t, "s", "s", "a?x"), edgeOn(t, "s", "s", "a?y")}}
			},
			Shape: "a?z",
			Want:  "a?x",
		},
		"a field clashing with a state variable is made fresh": {
			Diagram: func(t *testing.T) *core.Diagram {
				return &core.Diagram{States: []string{"s"}, Init: "s", Vars: map[string][]string{"s": {"x"}}, Edges: []core.Edge{edgeOn(t, "s", "s", "a?x")}}
			},
			Shape: "a?x",
			Want:  "a?x2",
		},
		"a field clashing with a field of another position of an edge of the shape is made fresh": {
			Diagram: func(t *testing.T) *core.Diagram {
				return &core.Diagram{States: []string{"s"}, Init: "s", Edges: []core.Edge{edgeOn(t, "s", "s", "c?x?y"), edgeOn(t, "s", "s", "c?y?x")}}
			},
			Shape: "c?x?y",
			Want:  "c?x2?y2",
		},
		"a field clashing with a field made fresh before it in the event is made fresh": {
			Diagram: func(t *testing.T) *core.Diagram {
				return &core.Diagram{States: []string{"s"}, Init: "s", Vars: map[string][]string{"s": {"a1", "a1_"}}, Edges: []core.Edge{edgeOn(t, "s", "s", "c?a1?a1_")}}
			},
			Shape: "c?a1?a1_",
			Want:  "c?a1_2?a1_3",
		},
		"a reachable edge names the event before an unreachable one": {
			Diagram: func(t *testing.T) *core.Diagram {
				return &core.Diagram{States: []string{"u", "s"}, Init: "s", Edges: []core.Edge{edgeOn(t, "u", "u", "a?p"), edgeOn(t, "s", "s", "a?q")}}
			},
			Shape: "a?z",
			Want:  "a?q",
		},
		"the edges of the reachable states name the event in the order of the states": {
			Diagram: func(t *testing.T) *core.Diagram {
				return &core.Diagram{States: []string{"s", "t"}, Init: "s", Edges: []core.Edge{edgeOn(t, "t", "s", "b?p"), edgeOn(t, "s", "t", "b?q")}}
			},
			Shape: "b?z",
			Want:  "b?q",
		},
		"an unreachable edge names the event of a shape no reachable edge has": {
			Diagram: func(t *testing.T) *core.Diagram {
				return &core.Diagram{States: []string{"s", "u"}, Init: "s", Edges: []core.Edge{edgeOn(t, "s", "s", "a"), edgeOn(t, "u", "u", "b?p")}}
			},
			Shape: "b?z",
			Want:  "b?p",
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := testCase.Diagram(t)
			shape, err := core.ParseEvent(testCase.Shape)
			if err != nil {
				t.Fatal(err)
			}

			// Exercise
			got := d.EventOfShape(shape)

			// Verify
			if diff := cmp.Diff(testCase.Want, got.Label()); diff != "" {
				t.Error(diff)
			}
		})
	}
}
