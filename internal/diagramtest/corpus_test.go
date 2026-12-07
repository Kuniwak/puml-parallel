package diagramtest

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestDiagramsYieldADiagramOfEveryDirectory(t *testing.T) {
	tests := map[string]struct {
		diagrams func(root string) ([]string, error)
		dirs     []string
	}{
		"CorpusDiagrams, of every root":                {diagrams: CorpusDiagrams, dirs: CorpusRoots},
		"GlobalDiagrams, of every promotion directory": {diagrams: GlobalDiagrams, dirs: PromotionDirs},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			paths, err := tt.diagrams("../..")

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			for _, dir := range tt.dirs {
				if !slices.ContainsFunc(paths, func(p string) bool { return strings.HasPrefix(p, "../../"+dir+"/") }) {
					t.Errorf("no diagram under %s", dir)
				}
			}
		})
	}
}

func TestGlobalDiagramsYieldNoRecordedExpansion(t *testing.T) {
	// Execute
	paths, err := GlobalDiagrams("../..")

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range paths {
		if strings.HasSuffix(p, ".expanded.puml") {
			t.Errorf("%s is a recorded expansion", p)
		}
	}
}

func TestRecordedExpansionsNameEveryGlobalDiagram(t *testing.T) {
	// Setup
	recorded := map[string]bool{}
	for _, r := range RecordedExpansions {
		recorded[r.Diagram] = true
	}

	// Execute
	paths, err := GlobalDiagrams("../..")

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	for _, p := range paths {
		rel := strings.TrimPrefix(filepath.ToSlash(p), "../../")
		found[rel] = true
		if !recorded[rel] {
			t.Errorf("%s has no entry in RecordedExpansions", rel)
		}
	}
	for _, r := range RecordedExpansions {
		if !found[r.Diagram] {
			t.Errorf("RecordedExpansions names %s, which is no global diagram of the promotion directories", r.Diagram)
		}
	}
}
