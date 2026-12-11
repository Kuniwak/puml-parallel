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
