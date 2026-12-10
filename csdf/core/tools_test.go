package core_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core/coretest"
)

func TestWarningString(t *testing.T) {
	cases := []struct {
		name string
		w    core.Warning
		want string
	}{
		{"a warning about an event of a map", core.Warning{Map: "doors", Event: "OPEN", Text: "t"}, "warning: doors OPEN: t"},
		{"an info about a map", core.Warning{Level: core.Info, Map: "doors", Text: "t"}, "info: doors: t"},
		{"a note about the whole", core.Warning{Level: core.Note, Text: "t"}, "note: t"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Execute
			got := c.w.String()

			// Assert
			if got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

func TestComposeAllFoldsLeftAndDropsWhatNoEdgeReaches(t *testing.T) {
	// Setup: a and c step on go together; b of the first is never reached.
	l := &core.Diagram{States: []string{"a", "b"}, Init: "a", Edges: []core.Edge{{Src: "a", Dst: "a", Event: coretest.Ev("go")}}}
	m := &core.Diagram{States: []string{"c"}, Init: "c", Edges: []core.Edge{{Src: "c", Dst: "c", Event: coretest.Ev("go")}}}
	r := &core.Diagram{States: []string{"d"}, Init: "d"}

	// Execute
	got, err := core.ComposeAll([]*core.Diagram{l, m, r}, []string{"go"})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]string{"a_c_d"}, got.States); diff != "" {
		t.Errorf("States (-want +got):\n%s", diff)
	}
}

func TestConstructorsKeepTheTitleAndTheLabels(t *testing.T) {
	d := &core.Diagram{Name: "N", Labels: map[string]string{"G": "稼働中"}, States: []string{"G"}, Init: "G",
		Vars: map[string][]string{"G": {"doors"}}, Edges: []core.Edge{{Src: "G", Dst: "G", Event: coretest.Ev("go")}}}
	cases := []struct {
		name string
		op   func() (*core.Diagram, error)
	}{
		{"Hide", func() (*core.Diagram, error) { return core.Hide(d, []string{"go"}) }},
		{"Reachable", func() (*core.Diagram, error) { return core.Reachable(d), nil }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Execute
			got, err := c.op()

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if got.Name != "N" || got.Labels["G"] != "稼働中" {
				t.Errorf("Name %q, Labels %v", got.Name, got.Labels)
			}
		})
	}
}
