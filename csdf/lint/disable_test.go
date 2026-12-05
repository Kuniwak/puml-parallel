package lint_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lint"
	"github.com/google/go-cmp/cmp"
)

const tauLoop = "@startuml\nstate \"s0\" as s0\n[*] --> s0\n' CSDF-LINT-DISABLE self-transition-divergence the loop is fair\ns0 --> s0 : tau\n@enduml\n"

func TestRunSkipsADisabledRuleOnItsEdge(t *testing.T) {
	// Setup
	in := mustInput(t, "a.puml", []byte(tauLoop), coreio.NoLift)

	// Execute
	findings := lint.Run([]lint.Rule{lint.SelfTransitionDivergenceRule{}}, in)

	// Assert
	if len(findings) != 0 {
		t.Errorf("want no finding, got %+v", findings)
	}
}

func TestRunKeepsADisabledRuleOnAnotherEdge(t *testing.T) {
	// Setup: the directive is on the edge of line 5; the tau loop is line 6.
	in := mustInput(t, "a.puml", []byte("@startuml\nstate \"s0\" as s0\nstate \"s1\" as s1\n[*] --> s0\n' CSDF-LINT-DISABLE self-transition-divergence fair\ns0 --> s1 : a\ns0 --> s0 : tau\n@enduml\n"), coreio.NoLift)

	// Execute
	findings := lint.Run([]lint.Rule{lint.SelfTransitionDivergenceRule{}}, in)

	// Assert
	var lines []int
	for _, f := range findings {
		if f.RuleID == "self-transition-divergence" {
			lines = append(lines, f.StartLine)
		}
	}
	if diff := cmp.Diff([]int{7}, lines); diff != "" {
		t.Error(diff)
	}
}

func TestAnInputBuiltWithoutNewInputDisablesNothing(t *testing.T) {
	// Setup: an Input holds CSDF-LINT-DISABLE lines only as NewInput read
	// and checked them, so one built by hand has none.
	read := mustInput(t, "a.puml", []byte(tauLoop), coreio.NoLift)
	in := &lint.Input{File: read.File, Diagram: read.Diagram}

	// Execute
	findings := lint.Run([]lint.Rule{lint.SelfTransitionDivergenceRule{}}, in)

	// Assert
	if len(findings) != 1 || findings[0].RuleID != "self-transition-divergence" {
		t.Errorf("want the divergence reported, got %+v", findings)
	}
}

func TestNewInputRefusesAMalformedDisable(t *testing.T) {
	// disabling is the source with line 4 as the directive and line 5 an edge.
	disabling := func(directive string) string {
		return "@startuml\nstate \"s0\" as s0\n[*] --> s0\n" + directive + "\ns0 --> s0 : tau\n@enduml\n"
	}
	testCases := map[string]struct {
		Source  string
		WantErr string
	}{
		"a known rule with a reason before an edge (representative value)": {
			Source: disabling("' CSDF-LINT-DISABLE self-transition-divergence fair"),
		},
		"an unknown rule (representative value)": {
			Source:  disabling("' CSDF-LINT-DISABLE no-such-rule fair"),
			WantErr: `a.puml:4: CSDF-LINT-DISABLE names the rule "no-such-rule", which csdflint does not have; csdflint -list-rules lists them`,
		},
		"no rule (lower boundary value)": {
			Source:  disabling("' CSDF-LINT-DISABLE"),
			WantErr: `a.puml:4: CSDF-LINT-DISABLE names the rule "", which csdflint does not have; csdflint -list-rules lists them`,
		},
		"no reason (lower boundary value)": {
			Source:  disabling("' CSDF-LINT-DISABLE self-transition-divergence"),
			WantErr: "a.puml:4: CSDF-LINT-DISABLE of self-transition-divergence gives no reason; write after the rule why its finding is no fault",
		},
		"unused-lint-disable itself (upper boundary value)": {
			Source:  disabling("' CSDF-LINT-DISABLE unused-lint-disable why"),
			WantErr: "a.puml:4: CSDF-LINT-DISABLE cannot disable unused-lint-disable",
		},
		"before no edge (lower boundary value)": {
			Source:  "@startuml\nstate \"s0\" as s0\n' CSDF-LINT-DISABLE self-transition-divergence fair\n[*] --> s0\n@enduml\n",
			WantErr: "a.puml:3: CSDF-LINT-DISABLE of self-transition-divergence is not followed by an edge on the next line, the edge it disables the rule on",
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := lint.NewInput("a.puml", []byte(tc.Source), coreio.NoLift)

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
	in := mustInput(t, "a.puml", []byte("@startuml\nstate \"s0\" as s0\nstate \"s1\" as s1\n[*] --> s0\n' CSDF-LINT-DISABLE self-transition-divergence fair\ns0 --> s1 : tau\n@enduml\n"), coreio.NoLift)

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
	in := mustInput(t, "a.puml", []byte(tauLoop), coreio.NoLift)

	// Execute
	findings := lint.Run([]lint.Rule{lint.SyntaxErrorRule{}}, in)

	// Assert
	if len(findings) != 0 {
		t.Errorf("want no finding, got %+v", findings)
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

func TestUnusedLintDisableIsAlwaysOn(t *testing.T) {
	// Setup: the default rules hold no unused-lint-disable, yet Run reports it.
	in := mustInput(t, "a.puml", []byte("@startuml\nstate \"s0\" as s0\nstate \"s1\" as s1\n[*] --> s0\n' CSDF-LINT-DISABLE self-transition-divergence fair\ns0 --> s1 : tau\n@enduml\n"), coreio.NoLift)

	// Execute
	findings := lint.Run(lint.DefaultRules(), in)

	// Assert
	var rules []string
	for _, f := range findings {
		rules = append(rules, f.RuleID)
	}
	if diff := cmp.Diff([]string{"unused-lint-disable"}, rules); diff != "" {
		t.Error(diff)
	}
	for _, r := range lint.Catalog() {
		if r.ID == "unused-lint-disable" && r.Description != "A CSDF-LINT-DISABLE line whose rule ran and reports nothing on its edge; always on, whatever rules run." {
			t.Errorf("the catalog does not say it is always on: %q", r.Description)
		}
	}
}
