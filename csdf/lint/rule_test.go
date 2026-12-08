package lint_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lint"
)

func TestRunAllKeepsTheInputsInTheOrderTheyWereGiven(t *testing.T) {
	// Arrange: two files that each trip one rule.
	first := mustInput(t, "first.puml", []byte("@startuml\nstate \"s0\" as s0\n[*] --> s0\ns0 --> s0 : a\n' CSDF-POST-MODE predicate\n@enduml\n"), coreio.NoLift)
	second := mustInput(t, "second.puml", []byte("@startuml\nbogus\n' CSDF-POST-MODE predicate\n@enduml\n"), coreio.NoLift)

	// Act
	findings := lint.RunAll(lint.DefaultRules(core.AsWritten), []*lint.Input{first, second})

	// Assert
	var files []string
	for _, f := range findings {
		files = append(files, f.File)
	}
	if got := strings.Join(files, ","); got != "first.puml,second.puml" {
		t.Errorf("want first.puml,second.puml, got %s", got)
	}
}
