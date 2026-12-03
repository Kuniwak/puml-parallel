package csdfreplwebcmd

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools/lifttest"
	"github.com/Kuniwak/puml-parallel/v14/tools/replweb"
)

// A prose version written in a natural-language glue's phrases is lifted
// through that glue, so its ∃ is spelled as one.
func TestProseOfLiftsAProseVersionThroughItsNaturalLanguageGlue(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is not on the PATH")
	}
	// Setup
	_, _, d, err := replweb.ReadDiagram("../../replweb/testdata/exists.puml")
	if err != nil {
		t.Fatal(err)
	}
	prose := lifttest.Written(t, `@startuml
' CSDF-LANGUAGE en 1
state "Idle" as idle
state "Done" as done
[*] --> idle
idle --> done : pick ; ⟦there is $x of type ‘Item’ such that (“x is on the shelf” and “x is not taken”)⟧ ;
@enduml
`)

	// Execute
	got, err := ProseOf(map[string]string{"en": prose}, d, cli.SpyProcInout().New())

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	guard := got["en"].Edges["idle"][0].Guard.Text
	if strings.Contains(guard, "⟦") || !strings.Contains(guard, "x is on the shelf") {
		t.Errorf("want the ∃ spelled, got %q", guard)
	}
}
