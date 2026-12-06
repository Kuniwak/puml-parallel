package rendering_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
)

func liftedEdgePost(t *testing.T, text string) (*core.Diagram, error) {
	t.Helper()
	post, err := step2test.Clause(text)
	if err != nil {
		t.Fatal(err)
	}
	start, err := step2test.Clause(`$n' == 0`)
	if err != nil {
		t.Fatal(err)
	}
	d := &core.Diagram{States: []string{"a"}, Vars: map[string][]string{"a": {"n"}}, Types: map[string]types.Type{"n": types.Named("N")},
		Init: "a", InitPost: start, Edges: []core.Edge{{Src: "a", Dst: "a", Event: core.Event{Channel: "GO"}, Post: post}},
		Language: &core.Language{Name: gomarkers.Language, Version: gomarkers.Markers}}
	raw, err := core.MarshalDiagram(d)
	if err != nil {
		t.Fatal(err)
	}
	lifted, err := rendering.Lifted(raw, gomarkers.Glue{})
	if err != nil {
		return nil, err
	}
	return core.UnmarshalDiagram(lifted)
}

func TestLiftedReadsAnAnyValueAsTheVariableAfterTheStepRangingOverTheType(t *testing.T) {
	// Execute
	got, err := liftedEdgePost(t, `csdfbuiltin.AnyValue($n', "N")`)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := clause.And{Conjuncts: []clause.Formula{clause.AnyValue{Var: clause.Free{Name: "n", Primed: true}, Type: "N"}}}
	if !clause.AlphaEqual(want, got.Edges[0].Post) {
		t.Errorf("want %#v, got %#v", want, got.Edges[0].Post)
	}
}

func TestLiftedRefusesAnAnyValueOfAVariableBeforeTheStep(t *testing.T) {
	// Execute
	_, err := liftedEdgePost(t, `csdfbuiltin.AnyValue($n, "N")`)

	// Assert
	if err == nil || !strings.Contains(err.Error(), "not a variable after the step") {
		t.Errorf("want an error naming a variable not after the step, got %v", err)
	}
}

func TestWriteClauseWritesAnAnyValueAsItsMarker(t *testing.T) {
	// Setup
	f := clause.And{Conjuncts: []clause.Formula{clause.AnyValue{Var: clause.Free{Name: "n", Primed: true}, Type: "N"}}}

	// Execute
	got, err := rendering.WriteClause(gomarkers.Glue{}, f, core.RolePost)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	text, err := clause.Print(got)
	if err != nil {
		t.Fatal(err)
	}
	if want := `csdfbuiltin.AnyValue($n', "N")`; text != want {
		t.Errorf("want %s, got %s", want, text)
	}
}
