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
	var lines []int
	for _, f := range findings {
		if f.RuleID == "self-transition-divergence" {
			lines = append(lines, f.StartLine)
		}
	}
	if diff := cmp.Diff([]int{5}, lines); diff != "" {
		t.Error(diff)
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

func TestRunWarnsOfADisableWhoseRuleDoesNotFireOnItsEdge(t *testing.T) {
	// Setup: the edge is no tau cycle, so the rule has nothing to say of it.
	in := lint.NewInput("a.puml", []byte("@startuml\nstate \"s0\" as s0\nstate \"s1\" as s1\n[*] --> s0\n' CSDF-LINT-DISABLE self-transition-divergence fair\ns0 --> s1 : tau\n@enduml\n"), coreio.NoLift)

	// Execute
	findings := lint.Run([]lint.Rule{lint.SelfTransitionDivergenceRule{}}, in)

	// Assert
	want := []lint.Finding{{
		File: "a.puml", StartLine: 5, EndLine: 5, RuleID: "unused-lint-disable", Severity: lint.SeverityWarn,
		Message: "This CSDF-LINT-DISABLE disables `self-transition-divergence` on the edge of line 6, but the rule reports nothing there. Remove the line, or move it before the edge the rule reports.",
	}}
	if diff := cmp.Diff(want, findings); diff != "" {
		t.Error(diff)
	}
}

func TestRunSaysNothingOfADisableWhoseRuleDidNotRun(t *testing.T) {
	// Setup
	in := lint.NewInput("a.puml", []byte(tauLoop), coreio.NoLift)

	// Execute
	findings := lint.Run([]lint.Rule{lint.SyntaxErrorRule{}}, in)

	// Assert
	if len(findings) != 0 {
		t.Errorf("want no finding, got %+v", findings)
	}
}

func TestCheckDisablesRefusesDisablingUnusedLintDisable(t *testing.T) {
	// Setup
	in := &lint.Input{File: "a.puml", Disables: []lint.Disable{{Line: 4, Rule: "unused-lint-disable", Reason: "why", EdgeLine: 5}}}

	// Execute
	err := lint.CheckDisables(in)

	// Assert
	want := "a.puml:4: CSDF-LINT-DISABLE cannot disable unused-lint-disable"
	if err == nil || err.Error() != want {
		t.Errorf("want %q, got %v", want, err)
	}
}

func TestCatalogListsUnusedLintDisable(t *testing.T) {
	for _, r := range lint.Catalog() {
		if r.ID == "unused-lint-disable" {
			return
		}
	}
	t.Error("unused-lint-disable is not in the catalog")
}
