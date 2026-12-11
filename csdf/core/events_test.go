package core_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

func diagramOnEvents(t *testing.T, vars []string, labels ...string) *core.Diagram {
	t.Helper()
	d := &core.Diagram{States: []string{"s"}, Init: "s"}
	if len(vars) > 0 {
		d.Vars = map[string][]string{"s": vars}
	}
	for _, l := range labels {
		d.Edges = append(d.Edges, edgeOn(t, "s", "s", l))
	}
	return d
}

func labelsOf(es []core.Event) []string {
	labels := []string{}
	for _, e := range es {
		labels = append(labels, e.Label())
	}
	return labels
}

func TestEvents(t *testing.T) {
	type testCase struct {
		Diagrams   func(t *testing.T) []*core.Diagram
		WantAll    []string
		WantCommon []string
	}

	testCases := map[string]testCase{
		"one diagram, each shape once, named after its first edge": {
			Diagrams: func(t *testing.T) []*core.Diagram {
				return []*core.Diagram{diagramOnEvents(t, nil, "b?x", "a", "b?y")}
			},
			WantAll:    []string{"a", "b?x"},
			WantCommon: []string{"a", "b?x"},
		},
		"no diagram": {
			Diagrams:   func(t *testing.T) []*core.Diagram { return nil },
			WantAll:    []string{},
			WantCommon: []string{},
		},
		"tau is no event": {
			Diagrams: func(t *testing.T) []*core.Diagram {
				return []*core.Diagram{diagramOnEvents(t, nil, "tau", "a")}
			},
			WantAll:    []string{"a"},
			WantCommon: []string{"a"},
		},
		"one channel with two shapes is two events, sorted by channel and then by directions": {
			Diagrams: func(t *testing.T) []*core.Diagram {
				return []*core.Diagram{diagramOnEvents(t, nil, "a?x", "ab", "a!y", "a", "a!y?z", "a1")}
			},
			WantAll:    []string{"a", "a!y", "a!y?z", "a?x", "a1", "ab"},
			WantCommon: []string{"a", "a!y", "a!y?z", "a?x", "a1", "ab"},
		},
		"a field is made fresh against the state variables of its diagram": {
			Diagrams: func(t *testing.T) []*core.Diagram {
				return []*core.Diagram{diagramOnEvents(t, []string{"x"}, "a?x")}
			},
			WantAll:    []string{"a?x2"},
			WantCommon: []string{"a?x2"},
		},
		"named after the first diagram with an edge of the shape": {
			Diagrams: func(t *testing.T) []*core.Diagram {
				return []*core.Diagram{diagramOnEvents(t, nil, "b"), diagramOnEvents(t, nil, "a?y", "b"), diagramOnEvents(t, nil, "a?x", "b")}
			},
			WantAll:    []string{"a?y", "b"},
			WantCommon: []string{"b"},
		},
		"common only with the same directions in every diagram": {
			Diagrams: func(t *testing.T) []*core.Diagram {
				return []*core.Diagram{diagramOnEvents(t, nil, "a?x", "c!x"), diagramOnEvents(t, nil, "a!x", "c!y")}
			},
			WantAll:    []string{"a!x", "a?x", "c!x"},
			WantCommon: []string{"c!x"},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			ds := testCase.Diagrams(t)

			// Exercise
			all := core.AllEvents(ds)
			common := core.CommonEvents(ds)

			// Verify
			if diff := cmp.Diff(testCase.WantAll, labelsOf(all)); diff != "" {
				t.Errorf("AllEvents (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(testCase.WantCommon, labelsOf(common)); diff != "" {
				t.Errorf("CommonEvents (-want +got):\n%s", diff)
			}
		})
	}
}

func TestDiagramEventsAreAllEventsOfTheDiagramAlone(t *testing.T) {
	// Setup
	d := diagramOnEvents(t, []string{"x"}, "out", "in?x", "in?y")

	// Execute
	got := labelsOf(d.Events())

	// Assert
	want := labelsOf(core.AllEvents([]*core.Diagram{d}))
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}
