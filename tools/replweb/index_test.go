package replweb

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v10/csdf/core"
	"github.com/google/go-cmp/cmp"
)

func TestIndexOfListsTheEdgesWithWhatTheyAreAndTheirLines(t *testing.T) {
	// Setup
	insert := core.Event{Channel: "insert", Fields: []core.Field{{Name: "coin"}}}
	d := &core.Diagram{
		States: []string{"idle", "busy"},
		Init:   "idle",
		Edges: []core.Edge{
			{Src: "idle", Dst: "busy", Event: insert, Line: 5},
			{Src: "busy", Dst: "idle", Event: core.Event{Channel: "tau"}, Line: 6},
		},
	}

	// Execute
	got := IndexOf(d)

	// Assert
	want := Index{States: []string{"idle", "busy"}, Edges: []IndexedEdge{
		{Src: "idle", Dst: "busy", Event: "insert?coin", Channel: "insert", Line: 5},
		{Src: "busy", Dst: "idle", Event: "tau", Channel: "tau", Line: 6},
	}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("index mismatch (-want +got):\n%s", diff)
	}
}

func TestIndexOfListsEachLocalEdgeOnceByItsFamily(t *testing.T) {
	// Setup
	open := core.Event{Channel: "OPEN", Fields: []core.Field{{Name: "id"}}}
	d := &core.Diagram{
		States:   []string{"running"},
		Init:     "running",
		Families: []core.FamilyStates{{Map: "users", States: []string{"none", "closed", "opened"}}},
		Edges: []core.Edge{
			{Src: "running", Dst: "running", Event: open, Moves: []core.Move{{Map: "users", Edge: 1, Src: "closed", Dst: "opened"}}},
			{Src: "running", Dst: "running", Event: open, Moves: []core.Move{{Map: "users", Edge: 1, Src: "closed", Dst: "opened"}}},
			{Src: "running", Dst: "running", Event: core.Event{Channel: "CLOSE"}, Moves: []core.Move{{Map: "users", Edge: 2, Src: "opened", Dst: "closed", Parallel: 1}}},
		},
	}

	// Execute
	got := IndexOf(d)

	// Assert
	want := Index{
		States:      []string{"running"},
		Edges:       []IndexedEdge{},
		LocalStates: map[string][]string{"users": {"none", "closed", "opened"}},
		Local: map[string][]IndexedLocalEdge{"users": {
			{Edge: 1, Src: "closed", Dst: "opened", Channel: "OPEN"},
			{Edge: 2, Src: "opened", Dst: "closed", Channel: "CLOSE", Parallel: 1},
		}},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("index mismatch (-want +got):\n%s", diff)
	}
}
