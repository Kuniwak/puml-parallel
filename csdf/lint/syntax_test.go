package lint_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lint"
)

func TestSyntaxErrorRule(t *testing.T) {
	type testCase struct {
		Source        string
		WantLine      int // 0 when no finding is wanted.
		WantInMessage string
	}

	testCases := map[string]testCase{
		"a line the grammar has no rule for is reported where the parser stopped (representative value)": {
			Source:        "@startuml\nstate \"s0\" as s0\nbogus\n' CSDF-POST-MODE predicate\n@enduml\n",
			WantLine:      3,
			WantInMessage: "unexpected syntax",
		},
		"a construct of the tools' own syntax is refused where it was written (representative value)": {
			Source:        "@startuml\nstate \"s0\" as s0\n[*] --> s0\ns0 --> s0 : a ; @eq(x, y)\n' CSDF-POST-MODE predicate\n@enduml\n",
			WantLine:      4,
			WantInMessage: "csdflint -rewrite",
		},
		"a promotion source is said not to be linted (representative value)": {
			Source:        "@startuml\nstate \"r\" as r {\n  r : m ; K ⇸ V\n  state \"m : (k : K) ⇸ V\" as rm <<promote>> {\n    state \"s\" as s\n    [*] --> s\n  }\n}\n[*] --> r\n' CSDF-POST-MODE predicate\n@enduml\n",
			WantLine:      4,
			WantInMessage: "csdflint does not lint a promotion source",
		},
		"clauses with holes, markers and ∧ get no finding (representative value)": {
			Source: "@startuml\n' CSDF-LANGUAGE go 2\nstate \"s0\" as s0\ns0 : m ; Map\nstate \"s1\" as s1\ns1 : m ; Map\n[*] --> s0 : csdfbuiltin.Empty($m')\ns0 --> s1 : put?k ; csdfbuiltin.Notin($k, $m) ∧ $k が有効 ; csdfbuiltin.Update($m', $m, $k, $k)\ns1 --> s0 : del?k ; csdfbuiltin.In($k, $m) ; csdfbuiltin.Frame($m', $m, $k)\nnote as channels\n  channel del : k\n  channel put : k\nend note\n' CSDF-POST-MODE predicate\n@enduml\n",
		},
		"a source that parses gets no finding (lower boundary value)": {
			Source: "@startuml\nstate \"s0\" as s0\n[*] --> s0\n' CSDF-POST-MODE predicate\n@enduml\n",
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Arrange & Act
			findings := lint.Run([]lint.Rule{lint.SyntaxErrorRule{}}, mustInput(t, "a.puml", []byte(testCase.Source), coreio.NoLift))

			// Assert
			if testCase.WantLine == 0 {
				if len(findings) != 0 {
					t.Fatalf("want no finding, got %v", findings)
				}
				return
			}
			if len(findings) != 1 {
				t.Fatalf("want 1 finding, got %d: %v", len(findings), findings)
			}
			got := findings[0]
			if got.Severity != lint.SeverityError {
				t.Errorf("want ERROR, got %s", got.Severity)
			}
			if got.RuleID != "syntax-error" {
				t.Errorf("want syntax-error, got %s", got.RuleID)
			}
			if got.File != "a.puml" {
				t.Errorf("want a.puml, got %s", got.File)
			}
			if got.StartLine != testCase.WantLine || got.EndLine != testCase.WantLine {
				t.Errorf("want lines %d-%[1]d, got %d-%d", testCase.WantLine, got.StartLine, got.EndLine)
			}
			if !strings.Contains(got.Message, testCase.WantInMessage) {
				t.Errorf("want the parser's own message, got %q", got.Message)
			}
		})
	}
}
