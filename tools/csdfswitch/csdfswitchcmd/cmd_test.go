package csdfswitchcmd

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v12/cli"
	"github.com/Kuniwak/puml-parallel/v12/tools"
	"github.com/google/go-cmp/cmp"
)

func TestNewMainFuncPrintsTheDiagramInOneRepresentation(t *testing.T) {
	// Setup
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()
	spy.Stdin = cli.StubStdin(strings.NewReader("@startuml\n' CSDF-REPRESENTATIONS ja python\nstate \"S\" as s\n[*] --> s : n は 0 \\n n == 0\n@enduml\n"))

	// Execute
	exitStatus := cmdFunc([]string{"-representation", "python"}, spy.New())

	// Assert
	if exitStatus != 0 {
		t.Fatalf("want 0, got %d: %s", exitStatus, spy.Stderr.String())
	}
	if diff := cmp.Diff("@startuml\n\nstate \"S\" as s\n[*] --> s : n == 0\n@enduml\n", spy.Stdout.String()); diff != "" {
		t.Error(diff)
	}
}

func TestNewMainFuncRefusesAnEdgeMissingTheRepresentation(t *testing.T) {
	// Setup
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()
	spy.Stdin = cli.StubStdin(strings.NewReader("@startuml\n' CSDF-REPRESENTATIONS ja python\nstate \"S\" as s\n[*] --> s : n は 0\n@enduml\n"))

	// Execute
	exitStatus := cmdFunc([]string{"-representation", "python"}, spy.New())

	// Assert
	if exitStatus == 0 || !strings.Contains(spy.Stderr.String(), "the edge [*] --> s at line 4 writes no clause in the representation python") {
		t.Errorf("want a refusal, got %d: %s", exitStatus, spy.Stderr.String())
	}
}
