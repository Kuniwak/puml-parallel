package lint_test

import (
	"errors"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/symmetry"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lint"
	"github.com/Kuniwak/puml-parallel/v14/lintreport"
	"github.com/google/go-cmp/cmp"
)

const symmetricSource = "@startuml\nstate \"s0\" as s0\n[*] --> s0\ns0 --> s0 : a\n' CSDF-POST-MODE predicate\n@enduml\n"

func TestSymmetryRulesReportWhatTheJudgeFinds(t *testing.T) {
	tests := map[string]struct {
		found []symmetry.Finding
		want  []lint.Finding
	}{
		"nothing found": {},
		"a clause telling the IDs apart, an ERROR on its edge": {
			found: []symmetry.Finding{{Line: 4, Why: "the atom 'x' tells the symmetric IDs apart"}},
			want: []lint.Finding{{Row: lintreport.Row{File: "a.puml", StartLine: 4, EndLine: 4, RuleID: "symmetric-tells-ids-apart", Severity: lint.SeverityError,
				Message: "SYMMETRIC is declared of types whose IDs this tells apart, so --symmetry would be unsound: the atom 'x' tells the symmetric IDs apart."}, EdgeLine: 4}},
		},
		"the whole declaration, an ERROR at the start edge of no edge": {
			found: []symmetry.Finding{{Why: "m.go:3: i is ordered"}},
			want: []lint.Finding{{Row: lintreport.Row{File: "a.puml", StartLine: 3, EndLine: 3, RuleID: "symmetric-tells-ids-apart", Severity: lint.SeverityError,
				Message: "SYMMETRIC is declared of types whose IDs this tells apart, so --symmetry would be unsound: m.go:3: i is ordered."}}},
		},
		"what could not be judged, a WARN": {
			found: []symmetry.Finding{{Line: 4, Why: "an argument has no type", Unjudged: true}},
			want: []lint.Finding{{Row: lintreport.Row{File: "a.puml", StartLine: 4, EndLine: 4, RuleID: "symmetric-unjudged", Severity: lint.SeverityWarn,
				Message: "Whether SYMMETRIC holds is not judged here, so a clean run does not say --symmetry is sound: an argument has no type."}, EdgeLine: 4}},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			in := mustInput(t, "a.puml", []byte(symmetricSource), coreio.NoLift)
			judge := func(*core.Diagram) ([]symmetry.Finding, error) { return tc.found, nil }

			// Execute
			got := lint.Run(lint.SymmetryRules(judge, func(err error) { t.Fatal(err) }), in)

			// Assert
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestSymmetryRulesJudgeOnceAndTellAFailure(t *testing.T) {
	// Setup
	in := mustInput(t, "a.puml", []byte(symmetricSource), coreio.NoLift)
	calls := 0
	failing := errors.New("the glue died")
	judge := func(*core.Diagram) ([]symmetry.Finding, error) { calls++; return nil, failing }
	var failed error

	// Execute
	got := lint.Run(lint.SymmetryRules(judge, func(err error) { failed = errors.Join(failed, err) }), in)

	// Assert
	if len(got) != 0 || calls != 1 || !errors.Is(failed, failing) {
		t.Errorf("findings %v, %d calls, failed %v; want none, one call, the failure told", got, calls, failed)
	}
}
