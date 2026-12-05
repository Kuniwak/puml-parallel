package csdf

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestParseLintDisableLine(t *testing.T) {
	tests := map[string]struct {
		line string
		want *LintDisableSyntax
	}{
		"a rule and a reason (representative value)": {
			line: "' CSDF-LINT-DISABLE some-rule the loop is meant\n",
			want: &LintDisableSyntax{Pos: Pos{Line: 6, Col: 1}, Rule: "some-rule", Reason: "the loop is meant"},
		},
		"tabs around it": {
			line: "\t'\tCSDF-LINT-DISABLE\tsome-rule\tmeant\t\n",
			want: &LintDisableSyntax{Pos: Pos{Line: 6, Col: 2}, Rule: "some-rule", Reason: "meant"},
		},
		"no reason (lower boundary value)": {
			line: "' CSDF-LINT-DISABLE some-rule\n",
			want: &LintDisableSyntax{Pos: Pos{Line: 6, Col: 1}, Rule: "some-rule"},
		},
		"no rule (lower boundary value)": {
			line: "' CSDF-LINT-DISABLE\n",
			want: &LintDisableSyntax{Pos: Pos{Line: 6, Col: 1}},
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
			var got *LintDisableSyntax
			for _, e := range tree.Body {
				if l, ok := e.(*LintDisableSyntax); ok {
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
	data, err := MarshalSyntaxTree(tree)
	if err != nil {
		t.Fatal(err)
	}
	back, err := UnmarshalSyntaxTree(data)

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
	_, err := UnmarshalSyntaxTree([]byte(`{"kind":"csdf-syntax-tree","version":3,"body":[]}`))

	// Assert
	if err == nil || !strings.Contains(err.Error(), "want kind \"csdf-syntax-tree\" version 4") {
		t.Errorf("want version 3 refused, got %v", err)
	}
}
