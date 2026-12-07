package tracechk_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
	"github.com/google/go-cmp/cmp"
)

func TestGraphEnabledShapes(t *testing.T) {
	// Setup
	d := step2test.MustRead(t, "@startuml\nstate \"a\" as a\nstate \"b\" as b\nb : n ; n\nstate \"c\" as c\n[*] --> a\na --> b : in?k ; ; $n' = $k\na --> c : in?j\na --> c : tau\nb --> a : out!n\nnote as channels\n  channel in : k\n  channel out : n\nend note\n@enduml\n")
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
	d := step2test.MustRead(t, "@startuml\nstate \"a\" as a\nstate \"b\" as b\nstate \"c\" as c\n[*] --> a\na --> b : x\nb --> c : tau\nc --> a : y\n@enduml\n")
	g := tracechk.GraphOf(d)

	// Execute
	after := g.After(map[string]bool{"a": true}, "x")
	none := g.After(map[string]bool{"a": true}, "y")
	bStable, cStable := g.Stable("b"), g.Stable("c")
	blockers := g.Blockers("b", []string{"y"})
	cRefusesX, cRefusesY := g.Refuses("c", []string{"x"}), g.Refuses("c", []string{"y"})

	// Assert
	if diff := cmp.Diff(map[string]bool{"b": true, "c": true}, after); diff != "" {
		t.Errorf("After: %s", diff)
	}
	if len(none) != 0 {
		t.Errorf("After an event no state has an edge for: %v", none)
	}
	if bStable || !cStable {
		t.Error("b has a tau edge and c none")
	}
	if diff := cmp.Diff([]core.Edge{edge(t, d, "b --> c")}, blockers); diff != "" {
		t.Errorf("Blockers: %s", diff)
	}
	if !cRefusesX || cRefusesY {
		t.Error("c refuses x and not y")
	}
}
