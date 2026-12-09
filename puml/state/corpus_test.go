package state

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/internal/diagramtest"
)

// TestParseReadsEveryDiagramOfTheRepository reads every diagram the
// examples and the tutorial hold, as PlantUML would draw them.
func TestParseReadsEveryDiagramOfTheRepository(t *testing.T) {
	paths, err := diagramtest.CorpusDiagrams("../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := Parse(path, bytes.NewReader(src), FileIncluder(filepath.Dir(path))); err != nil {
				t.Errorf("Parse() error = %v", err)
			}
		})
	}
}

// TestParseRefusesWhatPlantUMLRefuses reads puml/state/testdata/invalid, refusing
// what plantuml -checkonly refuses and reading what it reads.
func TestParseRefusesWhatPlantUMLRefuses(t *testing.T) {
	read := map[string]bool{"event_trailing_comma.puml": true, "event_unclosed_parenthesis.puml": true}
	paths, err := filepath.Glob("testdata/invalid/*.puml")
	if err != nil || len(paths) == 0 {
		t.Fatalf("no diagrams: %v", err)
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			_, err = Parse(path, bytes.NewReader(src), NoIncluder)
			if want := read[filepath.Base(path)]; (err == nil) != want {
				t.Errorf("want read %v, got error %v", want, err)
			}
		})
	}
}
