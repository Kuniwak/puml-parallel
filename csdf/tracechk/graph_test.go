package tracechk_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lts"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/google/go-cmp/cmp"
)

func TestGraphEnabledShapes(t *testing.T) {
	// Setup
	d := read(t, "@startuml\nstate \"a\" as a\nstate \"b\" as b\nb : n ; n\nstate \"c\" as c\n[*] --> a\na --> b : in?k ; ; $n' = $k\na --> c : in?j\na --> c : tau\nb --> a : out!n\nnote as channels\n  channel in : k\n  channel out : n\nend note\n@enduml\n")
	g := tracechk.GraphOf(d)

	// Execute
	got := g.EnabledShapes(map[string]bool{"a": true, "b": true})

	// Assert
	want := []core.Event{edge(t, d, "a --> b").Event, edge(t, d, "b --> a").Event}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Error(diff)
	}
}

func TestGraphStructure(t *testing.T) {
	// Setup
	d := read(t, "@startuml\nstate \"a\" as a\nstate \"b\" as b\nstate \"c\" as c\n[*] --> a\na --> b : x\nb --> c : tau\nc --> a : y\n@enduml\n")
	g := tracechk.GraphOf(d)

	// Execute
	after := g.After(map[string]bool{"a": true}, "x")
	none := g.After(map[string]bool{"a": true}, "y")

	// Assert
	if diff := cmp.Diff(map[string]bool{"b": true, "c": true}, after); diff != "" {
		t.Errorf("After: %s", diff)
	}
	if len(none) != 0 {
		t.Errorf("After an event no state has an edge for: %v", none)
	}
	if g.Stable("b") || !g.Stable("c") {
		t.Error("b has a tau edge and c none")
	}
	if diff := cmp.Diff([]core.Edge{edge(t, d, "b --> c")}, g.Blockers("b", []string{"y"})); diff != "" {
		t.Errorf("Blockers: %s", diff)
	}
	if !g.Refuses("c", []string{"x"}) || g.Refuses("c", []string{"y"}) {
		t.Error("c refuses x and not y")
	}
}

func TestGraphReadsAnEndEdgeAsATauStepToATerminatedState(t *testing.T) {
	// Setup
	d := read(t, "@startuml\nstate \"a\" as a\nstate \"b\" as b\n[*] --> a\na --> b : x\na --> [*]\n@enduml\n")
	g := tracechk.GraphOf(d)

	// Execute
	closure := g.TauClosure(map[string]bool{"a": true})
	ticked := g.After(closure, lts.Tick)

	// Assert
	if diff := cmp.Diff(map[string]bool{"a": true, "[*]": true}, closure); diff != "" {
		t.Errorf("TauClosure: %s", diff)
	}
	if g.Stable("a") || !g.Stable("[*]") {
		t.Error("a has an end edge, so is unstable; the terminated state is stable")
	}
	if len(ticked) != 1 || ticked["[*]"] {
		t.Errorf("After ✓: want one state past termination, got %v", ticked)
	}
	if !g.Refuses("[*]", []string{"x"}) || g.Refuses("[*]", []string{lts.Tick}) {
		t.Error("the terminated state refuses every visible event and accepts ✓")
	}
	if !g.Refuses("b", []string{lts.Tick}) {
		t.Error("a stable state other than the terminated one refuses ✓")
	}
	for s := range ticked {
		if !g.Refuses(s, []string{"x", lts.Tick}) {
			t.Error("nothing happens after ✓")
		}
	}
}
