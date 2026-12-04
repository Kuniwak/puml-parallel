package coreio_test

import (
	"os"
	"path/filepath"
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
