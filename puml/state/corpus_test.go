package state

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestParseReadsEveryDiagramOfTheRepository reads every diagram the
// examples and the tutorial hold, as PlantUML would draw them.
func TestParseReadsEveryDiagramOfTheRepository(t *testing.T) {
	var paths []string
	for _, root := range []string{"../../examples", "../../docs/tutorial"} {
		err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			// PlantUML refuses the diagrams of puml/state/testdata/invalid but two, and
			// TestParseRefusesWhatPlantUMLRefuses tells which.
			if err == nil && d.IsDir() && filepath.Base(path) == "invalid" {
				return filepath.SkipDir
			}
			if err == nil && !d.IsDir() && strings.HasSuffix(path, ".puml") {
				paths = append(paths, path)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(paths) < 100 {
		t.Fatalf("want the diagrams of the repository, got %d", len(paths))
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := Parse(path, src, FileIncluder(filepath.Dir(path))); err != nil {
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
			_, err = Parse(path, src, nil)
			if want := read[filepath.Base(path)]; (err == nil) != want {
				t.Errorf("want read %v, got error %v", want, err)
			}
		})
	}
}
