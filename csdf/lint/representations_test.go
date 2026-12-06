package lint_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lint"
	"github.com/google/go-cmp/cmp"
)

func TestRunRepresentationsReportsADisableUnusedInEveryRepresentationItsRuleRanIn(t *testing.T) {
	notTau := strings.Replace(tauLoop, "s0 --> s0 : tau", "s0 --> s0 : a", 1)
	divergence := []lint.Rule{lint.SelfTransitionDivergenceRule{}}
	unused := lint.Finding{
		File: "a.puml", StartLine: 4, EndLine: 4, RuleID: "unused-lint-disable", Severity: lint.SeverityWarn,
		Message: "This CSDF-LINT-DISABLE disables `self-transition-divergence` on the edge of line 5, but the rule reports nothing there. Remove the line, or move it before the edge the rule reports.",
	}
	testCases := map[string]struct {
		sources [2]string
		rules   [2][]lint.Rule
		want    []lint.Finding
	}{
		"used in one representation (representative value)": {sources: [2]string{tauLoop, notTau}, rules: [2][]lint.Rule{divergence, divergence}},
		"unused in both":                  {sources: [2]string{notTau, notTau}, rules: [2][]lint.Rule{divergence, divergence}, want: []lint.Finding{unused}},
		"unused where alone its rule ran": {sources: [2]string{notTau, tauLoop}, rules: [2][]lint.Rule{divergence, nil}, want: []lint.Finding{unused}},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			var runs []lint.RepresentationRun
			for i, src := range tc.sources {
				in, err := lint.NewInput("a.puml#"+string(rune('a'+i)), []byte(src), coreio.NoLift)
				if err != nil {
					t.Fatal(err)
				}
				runs = append(runs, lint.RepresentationRun{Rules: tc.rules[i], Input: in})
			}

			// Execute
			got := lint.RunRepresentations("a.puml", runs)

			// Verify
			if d := cmp.Diff(tc.want, got); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}
