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
	paths, err := GlobalDiagrams("../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range paths {
		if strings.HasSuffix(p, ".expanded.puml") {
			t.Errorf("%s is a recorded expansion", p)
		}
	}
	for _, dir := range PromotionDirs {
		if !containsUnder(paths, "../../"+dir+"/") {
			t.Errorf("no global diagram in %s", dir)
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
