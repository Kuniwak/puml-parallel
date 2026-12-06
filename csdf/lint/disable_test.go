package lint_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lint"
	"github.com/google/go-cmp/cmp"
)

const tauLoop = "@startuml\nstate \"s0\" as s0\n[*] --> s0\n' CSDF-LINT-DISABLE self-transition-divergence the loop is fair\ns0 --> s0 : tau\n@enduml\n"

func TestRunAppliesADisableToItsEdge(t *testing.T) {
	testCases := map[string]struct {
		Source string
		Rules  []lint.Rule
		Want   []lint.Finding
	}{
		"a disabled rule on its edge (representative value)": {
			Source: tauLoop,
			Rules:  []lint.Rule{lint.SelfTransitionDivergenceRule{}},
		},
		"a disabled rule on the start edge, an edge as any other (representative value)": {
			Source: "@startuml\nstate \"s0\" as s0\ns0 : n ; Nat\n' CSDF-LINT-DISABLE post-leaves-variable-free any start value is meant\n[*] --> s0\n@enduml\n",
			Rules:  []lint.Rule{lint.PostLeavesVariableFreeRule{}},
		},
		"a disabled rule on another edge (representative value)": {
			// The directive is on the edge of line 6; the tau loop is line 7.
			Source: "@startuml\nstate \"s0\" as s0\nstate \"s1\" as s1\n[*] --> s0\n' CSDF-LINT-DISABLE self-transition-divergence fair\ns0 --> s1 : a\ns0 --> s0 : tau\n@enduml\n",
			Rules:  []lint.Rule{lint.SelfTransitionDivergenceRule{}},
			Want: []lint.Finding{
				{
					File: "a.puml", StartLine: 5, EndLine: 5, RuleID: "unused-lint-disable", Severity: lint.SeverityWarn,
					Message: "This CSDF-LINT-DISABLE disables `self-transition-divergence` on the edge of line 6, but the rule reports nothing there. Remove the line, or move it before the edge the rule reports.",
				},
				{
					File: "a.puml", StartLine: 7, EndLine: 7, EdgeLine: 7, RuleID: "self-transition-divergence", Severity: lint.SeverityWarn,
					Message: "The tau edge `s0` -> `s0` lies on the cycle of tau edges `s0` -> `s0`, which the start reaches, and its guard is not false on its face, so the diagram may diverge: the cycle may run forever while nothing observable happens. If it cannot, prove the diagram livelock-free with csdflivelockfree; if it can, write a guard that excludes it, or make one of its edges observable.",
				},
			},
		},
		"a disable whose rule does not fire on its edge (representative value)": {
			// The edge is no tau cycle, so the rule has nothing to say of it.
			Source: "@startuml\nstate \"s0\" as s0\nstate \"s1\" as s1\n[*] --> s0\n' CSDF-LINT-DISABLE self-transition-divergence fair\ns0 --> s1 : tau\n@enduml\n",
			Rules:  []lint.Rule{lint.SelfTransitionDivergenceRule{}},
			Want: []lint.Finding{{
				File: "a.puml", StartLine: 5, EndLine: 5, RuleID: "unused-lint-disable", Severity: lint.SeverityWarn,
				Message: "This CSDF-LINT-DISABLE disables `self-transition-divergence` on the edge of line 6, but the rule reports nothing there. Remove the line, or move it before the edge the rule reports.",
			}},
		},
		"each line of a run on the edge after it (upper boundary value)": {
			// Line 4 disables the divergence of the tau loop of line 6; line
			// 5 disables a rule that reports nothing there.
			Source: "@startuml\nstate \"s0\" as s0\n[*] --> s0\n' CSDF-LINT-DISABLE self-transition-divergence fair\n' CSDF-LINT-DISABLE post-leaves-variable-free why\ns0 --> s0 : tau\n@enduml\n",
			Rules:  []lint.Rule{lint.SelfTransitionDivergenceRule{}, lint.PostLeavesVariableFreeRule{}},
			Want: []lint.Finding{{
				File: "a.puml", StartLine: 5, EndLine: 5, RuleID: "unused-lint-disable", Severity: lint.SeverityWarn,
				Message: "This CSDF-LINT-DISABLE disables `post-leaves-variable-free` on the edge of line 6, but the rule reports nothing there. Remove the line, or move it before the edge the rule reports.",
			}},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			in := mustInput(t, "a.puml", []byte(tc.Source), coreio.NoLift)

			// Execute
			findings := lint.Run(tc.Rules, in)

			// Assert
			if diff := cmp.Diff(tc.Want, findings); diff != "" {
				t.Error(diff)
			}
		})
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

func TestNewInputValidatesDisables(t *testing.T) {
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
		"a run of two rules before an edge (upper boundary value)": {
			Source: disabling("' CSDF-LINT-DISABLE self-transition-divergence fair\n' CSDF-LINT-DISABLE self-transition-repeatable why"),
		},
		"the same rule twice in a run (upper boundary value)": {
			Source:  disabling("' CSDF-LINT-DISABLE self-transition-divergence fair\n' CSDF-LINT-DISABLE self-transition-divergence again"),
			WantErr: "a.puml:5: CSDF-LINT-DISABLE of self-transition-divergence repeats the line 4 before the same edge",
		},
		"a run before no edge (lower boundary value)": {
			Source:  "@startuml\n' CSDF-LINT-DISABLE self-transition-divergence fair\n' CSDF-LINT-DISABLE self-transition-repeatable why\nstate \"s0\" as s0\n[*] --> s0\n@enduml\n",
			WantErr: "a.puml:2: CSDF-LINT-DISABLE of self-transition-divergence is not followed by an edge after its run of CSDF-LINT-DISABLE lines, the edge it disables the rule on",
		},
		"before no edge (lower boundary value)": {
			Source:  "@startuml\n' CSDF-LINT-DISABLE self-transition-divergence fair\nstate \"s0\" as s0\n[*] --> s0\n@enduml\n",
			WantErr: "a.puml:2: CSDF-LINT-DISABLE of self-transition-divergence is not followed by an edge after its run of CSDF-LINT-DISABLE lines, the edge it disables the rule on",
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

func TestCatalogListsTheRulesOfAGlueAfterTheDefaultRules(t *testing.T) {
	// Execute
	var ids []string
	for _, r := range lint.Catalog()[len(lint.DefaultRules()):] {
		ids = append(ids, r.ID)
	}

	// Assert
	if diff := cmp.Diff([]string{"atom-not-in-language", "atom-language-unchecked", "unused-lint-disable"}, ids); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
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
