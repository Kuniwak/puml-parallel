package lint_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lint"
	"github.com/google/go-cmp/cmp"
)

const tauLoop = "@startuml\nstate \"s0\" as s0\n[*] --> s0\n' CSDF-LINT-DISABLE self-transition-divergence the loop is fair\ns0 --> s0 : tau\n@enduml\n"

func TestNewInputReadsADisableWithTheLineOfItsEdge(t *testing.T) {
	// Execute
	in := lint.NewInput("a.puml", []byte(tauLoop), coreio.NoLift)

	// Assert
	want := []lint.Disable{{Line: 4, Rule: "self-transition-divergence", Reason: "the loop is fair", EdgeLine: 5}}
	if diff := cmp.Diff(want, in.Disables); diff != "" {
		t.Error(diff)
	}
}

func TestNewInputReadsADisableBeforeNoEdgeWithEdgeLineZero(t *testing.T) {
	// Execute
	in := lint.NewInput("a.puml", []byte("@startuml\nstate \"s0\" as s0\n' CSDF-LINT-DISABLE self-transition-divergence why\n[*] --> s0\n@enduml\n"), coreio.NoLift)

	// Assert
	want := []lint.Disable{{Line: 3, Rule: "self-transition-divergence", Reason: "why"}}
	if diff := cmp.Diff(want, in.Disables); diff != "" {
		t.Error(diff)
	}
}

func TestRunSkipsADisabledRuleOnItsEdge(t *testing.T) {
	// Setup
	in := lint.NewInput("a.puml", []byte(tauLoop), coreio.NoLift)

	// Execute
	findings := lint.Run([]lint.Rule{lint.SelfTransitionDivergenceRule{}}, in)

	// Assert
	if len(findings) != 0 {
		t.Errorf("want no finding, got %+v", findings)
	}
}

func TestRunKeepsADisabledRuleOnAnotherEdge(t *testing.T) {
	// Setup
	in := lint.NewInput("a.puml", []byte(tauLoop), coreio.NoLift)
	in.Disables[0].EdgeLine = 3

	// Execute
	findings := lint.Run([]lint.Rule{lint.SelfTransitionDivergenceRule{}}, in)

	// Assert
	if len(findings) != 1 || findings[0].StartLine != 5 {
		t.Errorf("want one finding on line 5, got %+v", findings)
	}
}
