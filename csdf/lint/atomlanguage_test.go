package lint_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lint"
	"github.com/Kuniwak/puml-parallel/v14/lintreport"
	"github.com/google/go-cmp/cmp"
)

func TestAtomNotInLanguageRule(t *testing.T) {
	// Setup
	source := strings.Join([]string{
		"@startuml",
		`state "s0" as s0`,
		"s0 : n ; Nat",
		"[*] --> s0 : $n' == 0",
		"s0 --> s0 : a ; $n > LIMIT ; $n' == $n",
		"s0 --> s0 : b ; $n > LIMIT ; $n' == $n",
		"@enduml",
		"",
	}, "\n")
	// A glue refusing every atom whose text holds LIMIT.
	asked := 0
	refusing := func(atom clause.AtomWire, role lint.Role) (string, error) {
		asked++
		if strings.Contains(strings.Join(atom.Text, ""), "LIMIT") {
			return "not a " + string(role), nil
		}
		return "", nil
	}

	// Execute
	findings := lint.Run([]lint.Rule{lint.AtomNotInLanguageRule{Lint: refusing}}, step2Input("a.puml", []byte(source)))

	// Assert
	message := "The guard atom `$n > LIMIT` is not one the glue reads: not a guard. Write it in the glue's language, or fix the glue's arguments if it reads a name they should define."
	want := []lint.Finding{
		{Row: lintreport.Row{File: "a.puml", StartLine: 5, EndLine: 5, RuleID: "atom-not-in-language", Severity: lint.SeverityError, Message: message}, EdgeLine: 5},
		{Row: lintreport.Row{File: "a.puml", StartLine: 6, EndLine: 6, RuleID: "atom-not-in-language", Severity: lint.SeverityError, Message: message}, EdgeLine: 6},
	}
	if diff := cmp.Diff(want, findings); diff != "" {
		t.Errorf("findings mismatch (-want +got):\n%s", diff)
	}
	if asked != 3 {
		t.Errorf("want each distinct atom asked once, 3 in all, got %d", asked)
	}
}

func TestAtomNotInLanguageRuleHandsAGlueFailureToFail(t *testing.T) {
	// Setup
	source := "@startuml\nstate \"s0\" as s0\ns0 : n ; Nat\n[*] --> s0 : $n' == 0\n@enduml\n"
	boom := errors.New("boom")
	var failed []error
	rule := lint.AtomNotInLanguageRule{
		Lint: func(clause.AtomWire, lint.Role) (string, error) { return "", boom },
		Fail: func(err error) { failed = append(failed, err) },
	}

	// Execute
	findings := lint.Run([]lint.Rule{rule}, step2Input("a.puml", []byte(source)))

	// Assert
	if len(findings) != 0 {
		t.Errorf("want no finding for a glue that failed, got %+v", findings)
	}
	if len(failed) != 1 || !errors.Is(failed[0], boom) {
		t.Errorf("want the failure handed to Fail once, got %v", failed)
	}
}

func TestAtomNotInLanguageRuleSaysAPostIsNotCheckedUnderNextStateFunc(t *testing.T) {
	// Setup
	source := strings.Join([]string{
		"@startuml",
		"' CSDF-POST-MODE next-state-func",
		`state "s0" as s0`,
		"s0 : n ; Nat",
		"[*] --> s0 : Init",
		"s0 --> s0 : a ; $n > 0 ; Dec",
		"@enduml",
		"",
	}, "\n")
	var roles []lint.Role
	asking := func(atom clause.AtomWire, role lint.Role) (string, error) {
		roles = append(roles, role)
		return "", nil
	}

	// Execute
	findings := lint.Run([]lint.Rule{lint.AtomNotInLanguageRule{Lint: asking}}, mustInput(t, "a.puml", []byte(source), coreio.NoLift))

	// Assert
	notChecked := func(post string) string {
		return "The post `" + post + "` is a next-state function, which the lint request of a glue does not ask of: whether the glue reads it is not checked under next-state-func. Run the diagram through the glue to see that it reads it."
	}
	want := []lint.Finding{
		{Row: lintreport.Row{File: "a.puml", StartLine: 5, EndLine: 5, RuleID: "atom-not-in-language", Severity: lint.SeverityHint, Message: notChecked("Init")}, EdgeLine: 5},
		{Row: lintreport.Row{File: "a.puml", StartLine: 6, EndLine: 6, RuleID: "atom-not-in-language", Severity: lint.SeverityHint, Message: notChecked("Dec")}, EdgeLine: 6},
	}
	if diff := cmp.Diff(want, findings); diff != "" {
		t.Errorf("findings mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]lint.Role{lint.RoleGuard}, roles); diff != "" {
		t.Errorf("want the guard alone asked (-want +got):\n%s", diff)
	}
}

func TestAtomLanguageUncheckedRuleSaysOnceOfAFileWithAtomsThatTheyAreNotChecked(t *testing.T) {
	tests := map[string]struct {
		source string
		want   []lint.Finding
	}{
		"atoms": {
			source: "@startuml\nstate \"s0\" as s0\ns0 : n ; Nat\n[*] --> s0 : $n' == 0\ns0 --> s0 : a ; $n > 0 ; $n' == $n\n@enduml\n",
			want: []lint.Finding{{
				Row: lintreport.Row{File: "a.puml", StartLine: 4, EndLine: 4, RuleID: "atom-language-unchecked", Severity: lint.SeverityHint,
					Message: "The atoms are not checked against the lean language: the lean glue does not answer lint, so atom-not-in-language does not run on them.",
				},
			}},
		},
		"no atom": {
			source: "@startuml\nstate \"s0\" as s0\n[*] --> s0\ns0 --> s0 : a\n@enduml\n",
			want:   nil,
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			findings := lint.Run([]lint.Rule{lint.AtomLanguageUncheckedRule{Language: "lean"}}, step2Input("a.puml", []byte(tc.source)))

			// Assert
			if diff := cmp.Diff(tc.want, findings); diff != "" {
				t.Errorf("findings mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAtomLanguageUncheckedRuleSaysOnceOfADiagramInThePostModeNextStateFunc(t *testing.T) {
	// Setup: a file-wide finding, of no edge, whatever the post mode.
	source := "@startuml\n' CSDF-POST-MODE next-state-func\nstate \"s0\" as s0\ns0 : n ; Nat\n[*] --> s0 : Init\ns0 --> s0 : a ; $n > 0 ; Dec\n@enduml\n"

	// Execute
	findings := lint.Run([]lint.Rule{lint.AtomLanguageUncheckedRule{Language: "lean"}}, mustInput(t, "a.puml", []byte(source), coreio.NoLift))

	// Assert
	want := []lint.Finding{{
		Row: lintreport.Row{File: "a.puml", StartLine: 5, EndLine: 5, RuleID: "atom-language-unchecked", Severity: lint.SeverityHint,
			Message: "The atoms are not checked against the lean language: the lean glue does not answer lint, so atom-not-in-language does not run on them.",
		},
	}}
	if diff := cmp.Diff(want, findings); diff != "" {
		t.Errorf("findings mismatch (-want +got):\n%s", diff)
	}
}
