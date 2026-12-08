package csdf

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
)

func TestBaseDirOf(t *testing.T) {
	testCases := map[string]struct {
		TreePath string
		Expected string
	}{
		"a tree file (representative value)":   {TreePath: "path/to/tree.json", Expected: "path/to"},
		"a tree file in the current directory": {TreePath: "tree.json", Expected: "."},
		"no location, e.g. standard input":     {TreePath: "", Expected: "."},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			if got := BaseDirOf(testCase.TreePath); got != testCase.Expected {
				t.Errorf("want %q, got %q", testCase.Expected, got)
			}
		})
	}
}

func TestBaseDirOfTree(t *testing.T) {
	testCases := map[string]struct {
		Path     string
		Expected string
	}{
		"a tree parsed from a file":                {Path: "path/to/G.puml", Expected: "path/to"},
		"a file in the current directory":          {Path: "G.puml", Expected: "."},
		"no path, e.g. parsed from standard input": {Path: "", Expected: "."},
	}
	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			if got := BaseDirOfTree(&cst.SyntaxTree{Path: testCase.Path}); got != testCase.Expected {
				t.Errorf("want %q, got %q", testCase.Expected, got)
			}
		})
	}
}
