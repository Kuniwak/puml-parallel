package lint_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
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
		"' CSDF-POST-MODE predicate\n@enduml",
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
	findings := lint.Run([]lint.Rule{lint.AtomNotInLanguageRule{Lint: refusing}}, step2Input(t, "a.puml", []byte(source)))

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
	source := "@startuml\nstate \"s0\" as s0\ns0 : n ; Nat\n[*] --> s0 : $n' == 0\n' CSDF-POST-MODE predicate\n@enduml\n"
	boom := errors.New("boom")
	var failed []error
	rule := lint.AtomNotInLanguageRule{
		Lint: func(clause.AtomWire, lint.Role) (string, error) { return "", boom },
		Fail: func(err error) { failed = append(failed, err) },
	}

	// Execute
	findings := lint.Run([]lint.Rule{rule}, step2Input(t, "a.puml", []byte(source)))

	// Assert
	if len(findings) != 0 {
		t.Errorf("want no finding for a glue that failed, got %+v", findings)
	}
	if len(failed) != 1 || !errors.Is(failed[0], boom) {
		t.Errorf("want the failure handed to Fail once, got %v", failed)
	}
}

func TestAtomNotInLanguageRuleAsksANextStatePostByLintFunction(t *testing.T) {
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
	var guards []string
	lintGuard := func(atom clause.AtomWire, role lint.Role) (string, error) {
		guards = append(guards, string(role)+" "+strings.Join(atom.Text, ""))
		return "", nil
	}
	var posts []string
	lintFunction := func(atom clause.AtomWire, role lint.Role) (string, error) {
		posts = append(posts, string(role)+" "+strings.Join(atom.Text, ""))
		if strings.Join(atom.Text, "") == "Dec" {
			return "Dec is not defined", nil
		}
		return "", nil
	}

	// Execute
	findings := lint.Run([]lint.Rule{lint.AtomNotInLanguageRule{Lint: lintGuard, LintFunction: lintFunction}}, mustInput(t, "a.puml", []byte(source), coreio.NoLift))

	// Assert
	want := []lint.Finding{
		{Row: lintreport.Row{File: "a.puml", StartLine: 6, EndLine: 6, RuleID: "atom-not-in-language", Severity: lint.SeverityError,
			Message: "The next-state function `Dec` is not one the glue reads: Dec is not defined. Write it in the glue's language, or fix the glue's arguments if it reads a name they should define."}, EdgeLine: 6},
	}
	if diff := cmp.Diff(want, findings); diff != "" {
		t.Errorf("findings mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"guard  > 0"}, guards); diff != "" {
		t.Errorf("want the guard alone asked by lint (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"post Init", "post Dec"}, posts); diff != "" {
		t.Errorf("want each post asked by lint_function (-want +got):\n%s", diff)
	}
}

func TestAtomLanguageUncheckedRuleSaysOnceOfAFileWithAtomsThatTheyAreNotChecked(t *testing.T) {
	tests := map[string]struct {
		source string
		want   []lint.Finding
	}{
		"atoms": {
			source: "@startuml\nstate \"s0\" as s0\ns0 : n ; Nat\n[*] --> s0 : $n' == 0\ns0 --> s0 : a ; $n > 0 ; $n' == $n\n' CSDF-POST-MODE predicate\n@enduml\n",
			want: []lint.Finding{{
				Row: lintreport.Row{File: "a.puml", StartLine: 4, EndLine: 4, RuleID: "atom-language-unchecked", Severity: lint.SeverityHint,
					Message: "The atoms are not checked against the lean language: the lean glue does not answer lint, so atom-not-in-language does not run on them.",
				},
			}},
		},
		"atoms of a diagram in the post mode next-state-func, of no edge": {
			source: "@startuml\n' CSDF-POST-MODE next-state-func\nstate \"s0\" as s0\ns0 : n ; Nat\n[*] --> s0 : Init\ns0 --> s0 : a ; $n > 0 ; Dec\n@enduml\n",
			want: []lint.Finding{{
				Row: lintreport.Row{File: "a.puml", StartLine: 5, EndLine: 5, RuleID: "atom-language-unchecked", Severity: lint.SeverityHint,
					Message: "The atoms are not checked against the lean language: the lean glue does not answer lint, so atom-not-in-language does not run on them.",
				},
			}},
		},
		"no atom": {
			source: "@startuml\nstate \"s0\" as s0\n[*] --> s0\ns0 --> s0 : a\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   nil,
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			findings := lint.Run([]lint.Rule{lint.AtomLanguageUncheckedRule{Language: "lean"}}, step2Input(t, "a.puml", []byte(tc.source)))

			// Assert
			if diff := cmp.Diff(tc.want, findings); diff != "" {
				t.Errorf("findings mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFunctionLanguageUncheckedRuleSaysOnceOfAFileWithNextStatePostsThatTheyAreNotChecked(t *testing.T) {
	tests := map[string]struct {
		source string
		want   []lint.Finding
	}{
		"next-state posts (representative value)": {
			source: "@startuml\n' CSDF-POST-MODE next-state-func\nstate \"s0\" as s0\ns0 : n ; Nat\n[*] --> s0 : Init\ns0 --> s0 : a ; $n > 0 ; Dec\n@enduml\n",
			want: []lint.Finding{{File: "a.puml", StartLine: 5, EndLine: 5, RuleID: "function-language-unchecked", Severity: lint.SeverityHint,
				Message: "The next-state functions are not checked against the python language: the python glue does not answer lint_function, so atom-not-in-language does not run on the posts."}},
		},
		"posts of the predicate mode (lower boundary value)": {
			source: "@startuml\nstate \"s0\" as s0\ns0 : n ; Nat\n[*] --> s0 : $n' == 0\n' CSDF-POST-MODE predicate\n@enduml\n",
		},
		"no post (lower boundary value)": {
			source: "@startuml\n' CSDF-POST-MODE next-state-func\nstate \"s0\" as s0\n[*] --> s0\ns0 --> s0 : a\n@enduml\n",
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			findings := lint.Run([]lint.Rule{lint.FunctionLanguageUncheckedRule{Language: "python"}}, mustInput(t, "a.puml", []byte(tc.source), coreio.NoLift))

			// Assert
			if diff := cmp.Diff(tc.want, findings); diff != "" {
				t.Errorf("findings mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// stubGlue answers lint and lint_function as the ops it supports say,
// recording each request.
type stubGlue struct {
	supports []protocol.Op
	asked    []string
}

func (g *stubGlue) Supports(op protocol.Op) bool { return slices.Contains(g.supports, op) }
func (g *stubGlue) Language() string             { return "python" }
func (g *stubGlue) Lint(atom clause.AtomWire, role string) (string, error) {
	g.asked = append(g.asked, "lint "+role)
	return "", nil
}
func (g *stubGlue) LintFunction(atom clause.AtomWire, role string) (string, error) {
	g.asked = append(g.asked, "lint_function "+role)
	return "", nil
}

func TestGlueRulesAskTheNextStatePostsOfAGlueAnsweringLintFunction(t *testing.T) {
	source := "@startuml\n' CSDF-POST-MODE next-state-func\nstate \"s0\" as s0\ns0 : n ; Nat\n[*] --> s0 : Init\ns0 --> s0 : a ; $n > 0 ; Dec\n@enduml\n"
	tests := map[string]struct {
		supports  []protocol.Op
		wantAsked []string
		wantRules []string
	}{
		"lint and lint_function (representative value)": {
			supports:  []protocol.Op{protocol.OpLint, protocol.OpLintFunction},
			wantAsked: []string{"lint_function post", "lint guard", "lint_function post"},
		},
		"lint alone (representative value)": {
			supports:  []protocol.Op{protocol.OpLint},
			wantAsked: []string{"lint guard"},
			wantRules: []string{"function-language-unchecked"},
		},
		"neither (lower boundary value)": {
			wantRules: []string{"atom-language-unchecked"},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			g := &stubGlue{supports: tc.supports}

			// Execute
			findings := lint.Run(lint.GlueRules(g, func(err error) { t.Fatal(err) }), mustInput(t, "a.puml", []byte(source), coreio.NoLift))

			// Assert
			if diff := cmp.Diff(tc.wantAsked, g.asked); diff != "" {
				t.Errorf("requests mismatch (-want +got):\n%s", diff)
			}
			var rules []string
			for _, f := range findings {
				rules = append(rules, f.RuleID)
			}
			if diff := cmp.Diff(tc.wantRules, rules); diff != "" {
				t.Errorf("rules of the findings mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestNoGlueRulesSayWhyTheAtomsAreNotChecked(t *testing.T) {
	tests := map[string]struct {
		language, because string
		want              string
	}{
		"a language whose glue is not found": {
			language: "go", because: "no glue of it is given, and csdfglue-go is not on the PATH",
			want: "The atoms are not checked against the go language: no glue of it is given, and csdfglue-go is not on the PATH, so atom-not-in-language does not run on them.",
		},
	}
	source := "@startuml\nstate \"s0\" as s0\ns0 : n ; Nat\n[*] --> s0 : $n' == 0\n' CSDF-POST-MODE predicate\n@enduml\n"
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			findings := lint.Run(lint.NoGlueRules(tc.language, tc.because), step2Input(t, "a.puml", []byte(source)))

			// Assert
			want := []lint.Finding{{
				Row: lintreport.Row{File: "a.puml", StartLine: 4, EndLine: 4, RuleID: "atom-language-unchecked", Severity: lint.SeverityHint, Message: tc.want},
			}}
			if diff := cmp.Diff(want, findings); diff != "" {
				t.Errorf("findings mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
