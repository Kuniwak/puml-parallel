package lint_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lint"
	"github.com/Kuniwak/puml-parallel/v14/lintreport"
	"github.com/google/go-cmp/cmp"
)

func TestSelfTransitionRepeatableRule(t *testing.T) {
	repeatable := func(line int, event string) lint.Finding {
		return lint.Finding{
			Row: lintreport.Row{
				File: "a.puml", StartLine: line, EndLine: line, RuleID: "self-transition-repeatable", Severity: lint.SeverityHint,
				Message: "State `s0` has a self-transition on `" + event + "`. This self-transition can occur again and again while its guard holds. Is the repetition (or observation) intended? If it is, say why on the line before the edge with ' CSDF-LINT-DISABLE self-transition-repeatable REASON; if not, send the edge to a second state, or write a guard its post makes false.",
			},
			EdgeLine: line,
		}
	}
	testCases := map[string]struct {
		Source string
		Want   []lint.Finding
	}{
		"an observable self-transition (representative value)": {
			Source: "@startuml\nstate \"s0\" as s0\n[*] --> s0\ns0 --> s0 : a\n@enduml\n",
			Want:   []lint.Finding{repeatable(4, "a")},
		},
		"a guarded self-transition is reported whatever its guard (representative value)": {
			Source: "@startuml\nstate \"s0\" as s0\n[*] --> s0\ns0 --> s0 : a ; the door is open\n@enduml\n",
			Want:   []lint.Finding{repeatable(4, "a")},
		},
		"a tau self-transition (lower boundary value)": {
			Source: "@startuml\nstate \"s0\" as s0\n[*] --> s0\ns0 --> s0 : tau\n@enduml\n",
		},
		"an edge to another state (lower boundary value)": {
			Source: "@startuml\nstate \"s0\" as s0\nstate \"s1\" as s1\n[*] --> s0\ns0 --> s1 : a\n@enduml\n",
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			in := mustInput(t, "a.puml", []byte(tc.Source), coreio.NoLift)
			if in.ParseErr != nil {
				t.Fatal(in.ParseErr)
			}

			// Execute
			findings := lint.Run([]lint.Rule{lint.SelfTransitionRepeatableRule{}}, in)

			// Assert
			if diff := cmp.Diff(tc.Want, findings); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestDefaultRulesHoldSelfTransitionRepeatable(t *testing.T) {
	for _, r := range lint.DefaultRules(core.AsWritten) {
		if r.ID() == "self-transition-repeatable" {
			return
		}
	}
	t.Error("self-transition-repeatable is not a default rule")
}
