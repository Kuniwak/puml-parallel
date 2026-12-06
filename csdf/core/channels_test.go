package core

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func diagramOn(channels ...string) *Diagram {
	d := &Diagram{States: []string{"s"}, Init: "s"}
	for _, c := range channels {
		d.Edges = append(d.Edges, Edge{Src: "s", Dst: "s", Event: Event{Channel: c}})
	}
	return d
}

func TestChannels(t *testing.T) {
	type testCase struct {
		Diagrams   []*Diagram
		WantAll    []string
		WantCommon []string
	}

	testCases := map[string]testCase{
		"no diagram": {
			Diagrams:   nil,
			WantAll:    []string{},
			WantCommon: []string{},
		},
		"one diagram, each channel once, sorted": {
			Diagrams:   []*Diagram{diagramOn("b", "a", "b")},
			WantAll:    []string{"a", "b"},
			WantCommon: []string{"a", "b"},
		},
		"two diagrams sharing one channel": {
			Diagrams:   []*Diagram{diagramOn("a", "b"), diagramOn("c", "b", "tau")},
			WantAll:    []string{"a", "b", "c", "tau"},
			WantCommon: []string{"b"},
		},
		"a diagram with no edge has no channel in common": {
			Diagrams:   []*Diagram{diagramOn("a"), diagramOn()},
			WantAll:    []string{"a"},
			WantCommon: []string{},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup: testCase.Diagrams

			// Exercise
			all := AllChannels(testCase.Diagrams)
			common := CommonChannels(testCase.Diagrams)

			// Verify
			if diff := cmp.Diff(testCase.WantAll, all); diff != "" {
				t.Errorf("AllChannels (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(testCase.WantCommon, common); diff != "" {
				t.Errorf("CommonChannels (-want +got):\n%s", diff)
			}
		})
	}
}

func diagramOnEvents(t *testing.T, vars []string, labels ...string) *Diagram {
	t.Helper()
	d := &Diagram{States: []string{"s"}, Init: "s"}
	if len(vars) > 0 {
		d.Vars = map[string][]string{"s": vars}
	}
	for _, l := range labels {
		e, err := ParseEvent(l)
		if err != nil {
			t.Fatal(err)
		}
		d.Edges = append(d.Edges, Edge{Src: "s", Dst: "s", Event: e})
	}
	return d
}

func labelsOf(es []Event) []string {
	labels := []string{}
	for _, e := range es {
		labels = append(labels, e.Label())
	}
	return labels
}

func TestEvents(t *testing.T) {
	type testCase struct {
		Diagrams   func(t *testing.T) []*Diagram
		WantAll    []string
		WantCommon []string
	}

	testCases := map[string]testCase{
		"one diagram, each shape once, named after its first edge": {
			Diagrams: func(t *testing.T) []*Diagram {
				return []*Diagram{diagramOnEvents(t, nil, "b?x", "a", "b?y")}
			},
			WantAll:    []string{"a", "b?x"},
			WantCommon: []string{"a", "b?x"},
		},
		"no diagram": {
			Diagrams:   func(t *testing.T) []*Diagram { return nil },
			WantAll:    []string{},
			WantCommon: []string{},
		},
		"tau is no event": {
			Diagrams: func(t *testing.T) []*Diagram {
				return []*Diagram{diagramOnEvents(t, nil, "tau", "a")}
			},
			WantAll:    []string{"a"},
			WantCommon: []string{"a"},
		},
		"one channel with two shapes is two events, sorted by channel and then by directions": {
			Diagrams: func(t *testing.T) []*Diagram {
				return []*Diagram{diagramOnEvents(t, nil, "a?x", "ab", "a!y", "a", "a!y?z", "a1")}
			},
			WantAll:    []string{"a", "a!y", "a!y?z", "a?x", "a1", "ab"},
			WantCommon: []string{"a", "a!y", "a!y?z", "a?x", "a1", "ab"},
		},
		"a field is made fresh against the state variables of its diagram": {
			Diagrams: func(t *testing.T) []*Diagram {
				return []*Diagram{diagramOnEvents(t, []string{"x"}, "a?x")}
			},
			WantAll:    []string{"a?x2"},
			WantCommon: []string{"a?x2"},
		},
		"named after the first diagram with an edge of the shape": {
			Diagrams: func(t *testing.T) []*Diagram {
				return []*Diagram{diagramOnEvents(t, nil, "b"), diagramOnEvents(t, nil, "a?y", "b"), diagramOnEvents(t, nil, "a?x", "b")}
			},
			WantAll:    []string{"a?y", "b"},
			WantCommon: []string{"b"},
		},
		"common only with the same directions in every diagram": {
			Diagrams: func(t *testing.T) []*Diagram {
				return []*Diagram{diagramOnEvents(t, nil, "a?x", "c!x"), diagramOnEvents(t, nil, "a!x", "c!y")}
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
			all := AllEvents(ds)
			common := CommonEvents(ds)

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
