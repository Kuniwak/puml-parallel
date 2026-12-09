package tracechk

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/logic"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
	"github.com/google/go-cmp/cmp"
)

// TestTheValuesOfAPathAreOfTheTypesNamedLikeThem holds the quantifiers of a
// report to the convention of obligation.Enabled: a value is of the type named
// like its variable or field.
func TestTheValuesOfAPathAreOfTheirDeclaredTypes(t *testing.T) {
	// Setup
	d, err := step2test.Read("test.puml", strings.NewReader("@startuml\nstate \"a\" as a\na : n ; Count\n[*] --> a : $n' = 0\na --> a : in?k ; ; $n' = $n + $k\nnote as channels\n  channel in : Step\nend note\n' CSDF-POST-MODE predicate\n@enduml\n"))
	if err != nil {
		t.Fatal(err)
	}
	r := run{}
	along, err := r.pathClauses(d, Path{d.Edges[0]})
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	f, err := r.some(along)
	if err != nil {
		t.Fatal(err)
	}
	tree := logic.TreeOf(f)

	// Assert
	if diff := cmp.Diff([]logic.Var{"n@0", "n@1", "k#1"}, tree.Vars); diff != "" {
		t.Error(diff)
	}
	if diff := cmp.Diff([]string{"Count", "Count", "Step"}, tree.Types); diff != "" {
		t.Error(diff)
	}
}
