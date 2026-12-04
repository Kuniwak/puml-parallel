package coreio_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
)

func TestReadDiagramResolvesIncludesAgainstTheBaseItIsGiven(t *testing.T) {
	// Arrange
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "S.puml"), []byte("@startuml\nstate \"S\" as s0\n[*] --> s0\n@enduml\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	raw := []byte("@startuml\n!include S.puml\n@enduml\n")

	// Act
	_, errInDir := coreio.ReadDiagram("", raw, coreio.BaseDir(dir))
	_, errElsewhere := coreio.ReadDiagram("", raw, coreio.BaseDir(t.TempDir()))

	// Assert
	if errInDir != nil {
		t.Errorf("coreio.ReadDiagram() against the directory of S.puml: error = %v", errInDir)
	}
	if errElsewhere == nil {
		t.Error("coreio.ReadDiagram() against a directory without S.puml: no error")
	}
}

func TestReadDiagramRefusesJSON(t *testing.T) {
	// Act
	_, err := coreio.ReadDiagram("", []byte(`{"kind":"csdf-syntax-tree","version":3,"body":[]}`), coreio.BaseDir("."))

	// Assert
	if err == nil || !strings.Contains(err.Error(), "want the diagram (PlantUML or PNG), not JSON") {
		t.Errorf("coreio.ReadDiagram(JSON) error = %v, want the refusal of JSON", err)
	}
}
