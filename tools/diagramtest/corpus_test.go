package diagramtest

import (
	"strings"
	"testing"
)

func TestCorpusDiagramsYieldsADiagramOfEveryRoot(t *testing.T) {
	paths, err := CorpusDiagrams("../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, root := range CorpusRoots {
		if !containsUnder(paths, "../../"+root+"/") {
			t.Errorf("no diagram under %s", root)
		}
	}
}

func TestGlobalDiagramsYieldsADiagramOfEveryDirectory(t *testing.T) {
	ds, err := GlobalDiagrams("../..")
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, d := range ds {
		if strings.HasSuffix(d.Path, ".expanded.puml") {
			t.Errorf("%s is a recorded expansion", d.Path)
		}
		paths = append(paths, d.Path)
	}
	for _, dir := range PromotionDirs {
		if !containsUnder(paths, "../../"+dir.Diagrams+"/") {
			t.Errorf("no global diagram in %s", dir.Diagrams)
		}
	}
}

func containsUnder(paths []string, prefix string) bool {
	for _, p := range paths {
		if strings.HasPrefix(p, prefix) {
			return true
		}
	}
	return false
}
