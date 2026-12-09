package lint_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lint"
	"github.com/Kuniwak/puml-parallel/v14/lintreport"
)

func TestEveryFindingOnAnEdgeCarriesTheEdgeLine(t *testing.T) {
	// Setup: lines 5 and 6 are edges, line 4 the start edge, an edge as any
	// other.
	source := "@startuml\nstate \"s0\" as s0\ns0 : n ; Nat\n[*] --> s0 : $n' = 0\ns0 --> s0 : tau ; $n > 0 ; $n' = $n - 1\ns0 --> s0 : a\n' CSDF-POST-MODE predicate\n@enduml\n"
	edges := map[int]bool{4: true, 5: true, 6: true}
	refuseAll := lint.AtomNotInLanguageRule{
		Lint: func(clause.AtomWire, lint.Role) (string, error) { return "no", nil },
		Fail: func(err error) { t.Fatal(err) },
	}
	rules := append(lint.DefaultRules(core.AsWritten), refuseAll)
	for _, rule := range rules {
		t.Run(rule.ID(), func(t *testing.T) {
			in := mustInput(t, "a.puml", []byte(source), coreio.NoLift)

			// Execute
			findings := rule.Check(in)

			// Assert
			for _, f := range findings {
				want := 0
				if edges[f.StartLine] {
					want = f.StartLine
				}
				if f.EdgeLine != want {
					t.Errorf("want EdgeLine %d, got %+v", want, f)
				}
			}
		})
	}
}

func TestRunMatchesADisableByTheEdgeLineNotTheStartLine(t *testing.T) {
	// Setup: a rule reporting the edge of line 5 from line 3.
	in := mustInput(t, "a.puml", []byte(loopOnA), coreio.NoLift)
	rule := fixedRule{id: "self-transition-repeatable", finding: lint.Finding{Row: lintreport.Row{File: "a.puml", StartLine: 3, EndLine: 3, RuleID: "self-transition-repeatable", Severity: lint.SeverityHint}, EdgeLine: 5}}

	// Execute
	findings := lint.Run([]lint.Rule{rule}, in)

	// Assert
	if len(findings) != 0 {
		t.Errorf("want the finding disabled, got %+v", findings)
	}
}

// fixedRule reports finding, whatever the input.
type fixedRule struct {
	id      string
	finding lint.Finding
}

func (r fixedRule) ID() string                       { return r.id }
func (fixedRule) Description() string                { return "" }
func (r fixedRule) Check(*lint.Input) []lint.Finding { return []lint.Finding{r.finding} }
