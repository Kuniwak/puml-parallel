package core_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
)

func diagramOn(channels ...string) *core.Diagram {
	d := &core.Diagram{States: []string{"s"}, Init: "s"}
	for _, c := range channels {
		d.Edges = append(d.Edges, core.Edge{Src: "s", Dst: "s", Event: core.Event{Channel: c}})
	}
	return d
}

func TestChannels(t *testing.T) {
	type testCase struct {
		Diagrams   []*core.Diagram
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
			Diagrams:   []*core.Diagram{diagramOn("b", "a", "b")},
			WantAll:    []string{"a", "b"},
			WantCommon: []string{"a", "b"},
		},
		"two diagrams sharing one channel": {
			Diagrams:   []*core.Diagram{diagramOn("a", "b"), diagramOn("c", "b", "tau")},
			WantAll:    []string{"a", "b", "c", "tau"},
			WantCommon: []string{"b"},
		},
		"a diagram with no edge has no channel in common": {
			Diagrams:   []*core.Diagram{diagramOn("a"), diagramOn()},
			WantAll:    []string{"a"},
			WantCommon: []string{},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup: testCase.Diagrams

			// Exercise
			all := core.AllChannels(testCase.Diagrams)
			common := core.CommonChannels(testCase.Diagrams)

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

func TestVisibleChannels(t *testing.T) {
	cases := map[string]struct {
		declared map[string][]types.Type
		edges    []string
		want     []string
	}{
		"declared only":           {declared: map[string][]types.Type{"a": nil}, want: []string{"a"}},
		"on an edge only":         {edges: []string{"b"}, want: []string{"b"}},
		"tau left out":            {edges: []string{"tau"}, want: []string{}},
		"declared and on an edge": {declared: map[string][]types.Type{"a": nil}, edges: []string{"a", "c"}, want: []string{"a", "c"}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := diagramOn(c.edges...)
			d.Channels = c.declared

			// Exercise
			got := d.VisibleChannels()

			// Verify
			if diff := cmp.Diff(c.want, got); diff != "" {
				t.Errorf("VisibleChannels (-want +got):\n%s", diff)
			}
		})
	}
}
