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
	d := &core.Diagram{PostMode: core.PostModePredicate, States: []string{"a"}, Vars: map[string][]string{"a": {"n"}}, Types: map[string]types.Type{"n": types.Named("N")},
		Init: "a", InitPost: start, Edges: []core.Edge{{Src: "a", Dst: "a", Event: core.Event{Channel: "GO"}, Post: post}},
		Language: &core.Language{Name: gomarkers.Language, Version: gomarkers.Markers}}
	return rendering.LiftDiagram(d, gomarkers.Glue{})
}

func TestLiftDiagramReadsAnAnyValueAsTheVariableAfterTheStepRangingOverTheType(t *testing.T) {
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

func TestLiftDiagramRefusesAnAnyValueOfAVariableBeforeTheStep(t *testing.T) {
	// Execute
	_, err := liftedEdgePost(t, `csdfbuiltin.AnyValue($n, "N")`)

	// Assert
	if err == nil || !strings.Contains(err.Error(), "not a variable after the step") {
		t.Errorf("want an error naming a variable not after the step, got %v", err)
	}
}
