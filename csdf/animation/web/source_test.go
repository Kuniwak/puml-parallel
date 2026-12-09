package web

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/google/go-cmp/cmp"
)

func TestSourceOfSaysOnWhichLinesEachStateIsWritten(t *testing.T) {
	// Setup
	source := "@startuml\nstate \"Idle\" as idle\nidle : n ; Nat\nstate \"Busy\" as busy\n[*] --> idle\nidle --> busy : go\n' CSDF-POST-MODE predicate\n@enduml\n"
	d, _, err := animation.ReadDiagram("test.puml", strings.NewReader(source), coreio.FileIncluder("."), coreio.NoLift)
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := SourceOf("two.puml", strings.NewReader(source), nil, d)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := Source{Files: []SourceFile{{Path: "two.puml", Text: source, States: map[string][]int{"idle": {2, 3}, "busy": {4}}}}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("source mismatch (-want +got):\n%s", diff)
	}
}

func TestSourceOfGivesEachLocalDiagramItsFamilyAndTheLinesOfItsEdges(t *testing.T) {
	// Setup
	source, err := os.ReadFile("../../../examples/csdfpromote/OPENCLOSE.puml")
	if err != nil {
		t.Fatal(err)
	}
	includes := map[string]string{}
	d, _, err := animation.ReadDiagram("test.puml", bytes.NewReader(source), coreio.RecordingIncluder(coreio.FileIncluder("../../../examples/csdfpromote"), includes), coreio.NoLift)
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := SourceOf("OPENCLOSE.puml", bytes.NewReader(source), includes, d)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Files) != 2 {
		t.Fatalf("files = %d, want 2", len(got.Files))
	}
	if diff := cmp.Diff(map[string][]int{"running": {7, 8}, "runningUsers": {10}}, got.Files[0].States); diff != "" {
		t.Errorf("states of the global diagram mismatch (-want +got):\n%s", diff)
	}
	local := got.Files[1]
	if local.Path != "local/USER.puml" || local.Map != "users" || local.Text != includes["local/USER.puml"] {
		t.Errorf("local file = %q of %q", local.Path, local.Map)
	}
	if diff := cmp.Diff(map[string][]int{"usrNone": {10}, "usrClosed": {11}, "usrOpened": {12}}, local.States); diff != "" {
		t.Errorf("local states mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]int{16, 17, 18}, local.Edges); diff != "" {
		t.Errorf("local edges mismatch (-want +got):\n%s", diff)
	}
}
