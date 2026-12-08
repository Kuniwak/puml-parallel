package csdf

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestParseLintDisableLine(t *testing.T) {
	tests := map[string]struct {
		line string
		want *cst.LintDisableSyntax
	}{
		"a rule and a reason (representative value)": {
			line: "' CSDF-LINT-DISABLE some-rule the loop is meant\n",
			want: &cst.LintDisableSyntax{Pos: cst.Pos{Line: 6, Col: 1}, Rule: "some-rule", Reason: "the loop is meant"},
		},
		"tabs around it": {
			line: "\t'\tCSDF-LINT-DISABLE\tsome-rule\tmeant\t\n",
			want: &cst.LintDisableSyntax{Pos: cst.Pos{Line: 6, Col: 2}, Rule: "some-rule", Reason: "meant"},
		},
		"no reason (lower boundary value)": {
			line: "' CSDF-LINT-DISABLE some-rule\n",
			want: &cst.LintDisableSyntax{Pos: cst.Pos{Line: 6, Col: 1}, Rule: "some-rule"},
		},
		"no rule (lower boundary value)": {
			line: "' CSDF-LINT-DISABLE\n",
			want: &cst.LintDisableSyntax{Pos: cst.Pos{Line: 6, Col: 1}},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			tree, err := Parse("", withInputs(tt.line))

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			var got *cst.LintDisableSyntax
			for _, e := range tree.Body {
				if l, ok := e.(*cst.LintDisableSyntax); ok {
					got = l
				}
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
		})
	}
}

func TestALintDisableLineIsNoPartOfThePlainDiagram(t *testing.T) {
	// Execute
	_, err := parseAccepting(withInputs("' CSDF-LINT-DISABLE some-rule meant\n"))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
}

func TestALintDisableLineCrossesTheSyntaxTreeJSON(t *testing.T) {
	// Setup
	tree, err := Parse("", withInputs("' CSDF-LINT-DISABLE some-rule meant so\n"))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	data, err := cst.MarshalSyntaxTree(tree)
	if err != nil {
		t.Fatal(err)
	}
	back, err := cst.UnmarshalSyntaxTree(data)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `{"kind":"lint_disable","line":6,"col":1,"rule":"some-rule","reason":"meant so"}`) {
		t.Errorf("the syntax tree JSON holds no lint_disable element: %s", data)
	}
	if diff := cmp.Diff(tree.Body, back.Body); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
}

func TestTheSyntaxTreeJSONOfVersion3IsRefused(t *testing.T) {
	// Execute: version 3 knows no lint_disable element.
	_, err := cst.UnmarshalSyntaxTree([]byte(`{"kind":"csdf-syntax-tree","version":3,"body":[]}`))

	// Assert
	if err == nil || !strings.Contains(err.Error(), "want kind \"csdf-syntax-tree\" version 5") {
		t.Errorf("want version 3 refused, got %v", err)
	}
}

func TestLintDisablesBindsARunOfLinesToTheEdgeAfterIt(t *testing.T) {
	testCases := map[string]struct {
		Source string
		Want   []cst.LintDisable
	}{
		"before an edge (representative value)": {
			Source: "@startuml\nstate \"s0\" as s0\n[*] --> s0\n' CSDF-LINT-DISABLE some-rule fair\ns0 --> s0 : tau\n@enduml\n",
			Want:   []cst.LintDisable{{Line: 4, Rule: "some-rule", Reason: "fair", EdgeLine: 5}},
		},
		"before the start edge, an edge as any other (representative value)": {
			Source: "@startuml\nstate \"s0\" as s0\n' CSDF-LINT-DISABLE some-rule why\n[*] --> s0\n@enduml\n",
			Want:   []cst.LintDisable{{Line: 3, Rule: "some-rule", Reason: "why", EdgeLine: 4}},
		},
		"before no edge (lower boundary value)": {
			Source: "@startuml\n' CSDF-LINT-DISABLE some-rule why\nstate \"s0\" as s0\n[*] --> s0\n@enduml\n",
			Want:   []cst.LintDisable{{Line: 2, Rule: "some-rule", Reason: "why"}},
		},
		"a run of lines before an edge (upper boundary value)": {
			Source: "@startuml\nstate \"s0\" as s0\n[*] --> s0\n' CSDF-LINT-DISABLE some-rule fair\n' CSDF-LINT-DISABLE other-rule why\ns0 --> s0 : tau\n@enduml\n",
			Want:   []cst.LintDisable{{Line: 4, Rule: "some-rule", Reason: "fair", EdgeLine: 6}, {Line: 5, Rule: "other-rule", Reason: "why", EdgeLine: 6}},
		},
		"a run of lines before no edge (lower boundary value)": {
			Source: "@startuml\n' CSDF-LINT-DISABLE some-rule fair\n' CSDF-LINT-DISABLE other-rule why\nstate \"s0\" as s0\n[*] --> s0\n@enduml\n",
			Want:   []cst.LintDisable{{Line: 2, Rule: "some-rule", Reason: "fair"}, {Line: 3, Rule: "other-rule", Reason: "why"}},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			tree, err := Parse("", tc.Source)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			got := cst.LintDisables(tree)

			// Assert
			if diff := cmp.Diff(tc.Want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}
