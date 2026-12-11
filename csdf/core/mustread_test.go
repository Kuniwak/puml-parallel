package core

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMustReadDiagramFileReadsTheDiagram(t *testing.T) {
	// Setup
	path := filepath.Join(t.TempDir(), "d.json")
	raw, err := MarshalDiagram(&Diagram{Name: "d", PostMode: PostModePredicate, States: []string{"s"}, Vars: map[string][]string{"s": nil}, Init: "s"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}

	// Execute
	d := MustReadDiagramFile(path)

	// Assert
	if d.Init != "s" {
		t.Errorf("Init = %q, want s", d.Init)
	}
}

func TestMustReadDiagramFilePanicsOnNoDiagram(t *testing.T) {
	// Assert
	defer func() {
		if recover() == nil {
			t.Error("no panic, want one")
		}
	}()

	// Execute
	MustReadDiagramFile(filepath.Join(t.TempDir(), "none.json"))
}
