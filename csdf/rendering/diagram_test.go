package rendering_test

import (
	"errors"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
)

func TestMarkRefusesAClauseItsGlueDoesNotReadBackNamingItsPlace(t *testing.T) {
	// Setup
	guard, err := step2test.Clause("@eq(n, 0) ∧ $n は小さい")
	if err != nil {
		t.Fatal(err)
	}
	d := &core.Diagram{States: []string{"a"}, Edges: []core.Edge{{Src: "a", Dst: "a", Event: core.Event{Channel: "e"}, Guard: guard}}}

	// Execute
	_, err = rendering.Mark(d, gomarkers.Glue{})

	// Assert
	var ce *rendering.ClauseError
	if !errors.As(err, &ce) {
		t.Fatalf("want a *rendering.ClauseError, got %v", err)
	}
	if ce.Place != "a --> a : e" || ce.Role != core.RoleGuard || ce.Clause != "@eq(n, 0) ∧ $n は小さい" || ce.Err == nil {
		t.Errorf("got %+v", *ce)
	}
	var re *rendering.Error
	if !errors.As(err, &re) {
		t.Errorf("want a *rendering.Error in %v", err)
	}
}
