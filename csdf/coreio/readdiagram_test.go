package coreio_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
)

func TestReadDiagramResolvesIncludesAgainstTheBaseItIsGiven(t *testing.T) {
	cases := map[string]struct {
		base    func(t *testing.T, dir string) coreio.Base
		wantErr bool
	}{
		"the directory of S.puml":    {base: func(_ *testing.T, dir string) coreio.Base { return coreio.BaseDir(dir) }},
		"a directory without S.puml": {base: func(t *testing.T, _ string) coreio.Base { return coreio.BaseDir(t.TempDir()) }, wantErr: true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "S.puml"), []byte("@startuml\nstate \"S\" as s0\n[*] --> s0\n' CSDF-POST-MODE predicate\n@enduml\n"), 0o644); err != nil {
				t.Fatal(err)
			}

			// Execute
			_, err := coreio.ReadDiagram("", strings.NewReader("@startuml\n!include S.puml\n@enduml\n"), c.base(t, dir))

			// Assert
			if (err != nil) != c.wantErr {
				t.Errorf("coreio.ReadDiagram() error = %v, want an error: %v", err, c.wantErr)
			}
		})
	}
}

func TestReadDiagramRefusesJSON(t *testing.T) {
	// Execute
	_, err := coreio.ReadDiagram("", strings.NewReader(`{"kind":"csdf-syntax-tree","version":3,"body":[]}`), coreio.BaseDir("."))

	// Assert
	if err == nil || !strings.Contains(err.Error(), "want the diagram (PlantUML or PNG), not JSON") {
		t.Errorf("coreio.ReadDiagram(JSON) error = %v, want the refusal of JSON", err)
	}
}

func TestBaseOf(t *testing.T) {
	// Setup
	tree := &cst.SyntaxTree{Path: "dir/G.puml"}
	cases := map[string]struct {
		base coreio.Base
		want string
	}{
		"of the tree": {base: coreio.BaseOfTree(), want: "dir"},
		"a given one": {base: coreio.BaseDir("elsewhere"), want: "elsewhere"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := c.base(tree)

			// Assert
			if got != c.want {
				t.Errorf("base() = %q, want %q", got, c.want)
			}
		})
	}
}
