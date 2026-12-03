package replweb

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v13/csdf/core"
	"github.com/google/go-cmp/cmp"
)

func TestTableOfSaysWhatEachEventDoesInEachState(t *testing.T) {
	// Setup
	d := &core.Diagram{
		States: []string{"idle", "busy"},
		Init:   "idle",
		Edges: []core.Edge{
			{Src: "idle", Dst: "busy", Event: core.Event{Channel: "start"}},
			{Src: "busy", Dst: "idle", Event: core.Event{Channel: "stop"}},
		},
	}

	// Execute
	got := TableOf(d)

	// Assert
	want := &Table{
		Columns: []string{"start", "stop"},
		Rows: []TableRow{
			{State: "idle", Name: "idle", Cells: [][]TableOutcome{{{Text: "→ busy", Goto: "busy"}}, {{Text: "×", Refuse: true}}}},
			{State: "busy", Name: "busy", Cells: [][]TableOutcome{{{Text: "×", Refuse: true}}, {{Text: "→ idle", Goto: "idle"}}}},
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("table mismatch (-want +got):\n%s", diff)
	}
}

func TestTableOfSaysWhyThereIsNoTableOfADiagramThatMayDiverge(t *testing.T) {
	// Setup
	d := &core.Diagram{
		States: []string{"a"},
		Init:   "a",
		Edges:  []core.Edge{{Src: "a", Dst: "a", Event: core.Event{Channel: "tau"}}},
	}

	// Execute
	got := TableOf(d)

	// Assert
	if got.Error == "" || got.Rows != nil {
		t.Errorf("table = %+v, want none, saying why", got)
	}
}
