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

func TestCheckDisables(t *testing.T) {
	testCases := map[string]struct {
		Disable lint.Disable
		WantErr string
	}{
		"a known rule with a reason before an edge (representative value)": {
			Disable: lint.Disable{Line: 4, Rule: "self-transition-divergence", Reason: "fair", EdgeLine: 5},
		},
		"an unknown rule (representative value)": {
			Disable: lint.Disable{Line: 4, Rule: "no-such-rule", Reason: "fair", EdgeLine: 5},
			WantErr: `a.puml:4: CSDF-LINT-DISABLE names the rule "no-such-rule", which csdflint does not have; csdflint -list-rules lists them`,
		},
		"no rule (lower boundary value)": {
			Disable: lint.Disable{Line: 4},
			WantErr: `a.puml:4: CSDF-LINT-DISABLE names the rule "", which csdflint does not have; csdflint -list-rules lists them`,
		},
		"no reason (lower boundary value)": {
			Disable: lint.Disable{Line: 4, Rule: "self-transition-divergence", EdgeLine: 5},
			WantErr: "a.puml:4: CSDF-LINT-DISABLE of self-transition-divergence gives no reason; write after the rule why its finding is no fault",
		},
		"before no edge (lower boundary value)": {
			Disable: lint.Disable{Line: 4, Rule: "self-transition-divergence", Reason: "fair"},
			WantErr: "a.puml:4: CSDF-LINT-DISABLE of self-transition-divergence is not followed by an edge on the next line, the edge it disables the rule on",
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			in := &lint.Input{File: "a.puml", Disables: []lint.Disable{tc.Disable}}

			// Execute
			err := lint.CheckDisables(in)

			// Assert
			got := ""
			if err != nil {
				got = err.Error()
			}
			if got != tc.WantErr {
				t.Errorf("want %q, got %q", tc.WantErr, got)
			}
		})
	}
}
