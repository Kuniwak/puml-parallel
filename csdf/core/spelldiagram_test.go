package core_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/google/go-cmp/cmp"
)

func TestSpellDiagramShouldSpellEveryClauseInItsRole(t *testing.T) {
	// Setup
	atom := func(text string) clause.And {
		return clause.And{Conjuncts: []clause.Formula{clause.Atom{Parts: []clause.Part{clause.Text(text)}}}}
	}
	d := &core.Diagram{
		Language: &core.Language{Name: "go", Version: "2"},
		InitPost: atom("init"),
		Edges:    []core.Edge{{Src: "a", Dst: "a", Guard: atom("g"), Post: atom("p")}},
		Ends:     []core.End{{Src: "a", Guard: atom("e")}},
	}
	spell := func(f clause.And, role core.Role, recorded *core.Language) (clause.And, error) {
		text, err := clause.Print(f)
		if err != nil {
			return clause.And{}, err
		}
		return atom(text + " as " + string(role) + " of " + recorded.Name), nil
	}

	before := *d

	// Execute
	got, err := core.SpellDiagram(d, spell)

	// Assert
	if err != nil {
		t.Fatalf("SpellDiagram() error = %v", err)
	}
	want := &core.Diagram{
		Language: d.Language,
		InitPost: atom("init as post of go"),
		Edges:    []core.Edge{{Src: "a", Dst: "a", Guard: atom("g as guard of go"), Post: atom("p as post of go")}},
		Ends:     []core.End{{Src: "a", Guard: atom("e as guard of go")}},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("SpellDiagram() mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(&before, d); diff != "" {
		t.Errorf("SpellDiagram() changed its argument (-before +after):\n%s", diff)
	}
}
