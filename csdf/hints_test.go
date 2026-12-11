package csdf

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
	"github.com/google/go-cmp/cmp"
)

func TestParseReadsAHintReadsLineAsWritten(t *testing.T) {
	// Execute
	tree, err := Parse("", strings.NewReader("@startuml\n' CSDF-HINT-READS a: $x, b: $y $z\n@enduml\n"))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := []cst.Element{&cst.ReadsSyntax{Pos: cst.Pos{Line: 2, Col: 1}, Directive: cst.Directive{BodyCol: 19}, Text: "a: $x, b: $y $z"}}
	if diff := cmp.Diff(want, tree.Body); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
}

func TestALintDisableBindsToTheEdgeAfterARunHoldingHintLines(t *testing.T) {
	// Setup
	tree, err := Parse("", strings.NewReader("@startuml\nstate \"s\" as s\ns : n\n[*] --> s : Start()\n' CSDF-LINT-DISABLE some-rule meant\n' CSDF-HINT-UNCHANGED n\n' CSDF-HINT-READS n: $n\ns --> s : tick ; ; Tick($n)\n@enduml\n"))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got := cst.LintDisables(tree)

	// Assert
	want := []cst.LintDisable{{Line: 5, Rule: "some-rule", Reason: "meant", EdgeLine: 8}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
}
