package diagramtest

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// CorpusRoots are the directories, relative to the root of the repository,
// whose diagrams are valid: the tests that read every diagram walk them. A
// directory named invalid under one holds diagrams PlantUML refuses and is
// skipped.
var CorpusRoots = []string{"examples", "docs/tutorial", "csdf/testdata/promote", "csdf/bmc/explore/testdata"}

// CorpusDiagrams is every .puml file under the roots of the repository at
// repo, in the order the roots are listed and walked. A root that yields no
// diagram is an error, so a root that moved is noticed.
func CorpusDiagrams(repo string) ([]string, error) {
	var out []string
	for _, root := range CorpusRoots {
		var found []string
		err := filepath.WalkDir(filepath.Join(repo, root), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && d.Name() == "invalid" {
				return filepath.SkipDir
			}
			if !d.IsDir() && strings.HasSuffix(path, ".puml") {
				found = append(found, path)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		if len(found) == 0 {
			return nil, fmt.Errorf("no diagram under the corpus root %s", root)
		}
		out = append(out, found...)
	}
	return out, nil
}

// PromotionDirs are the directories, relative to the root of the
// repository, of the global diagrams the promotion tests expand.
var PromotionDirs = []string{"examples/csdfpromote", "csdf/testdata/promote", "docs/tutorial/en/diagrams"}

// RecordedExpansion is a global diagram and the file its expansion is
// recorded in, both relative to the root of the repository.
type RecordedExpansion struct {
	Diagram   string
	Expansion string
}

// RecordedExpansions are the expansions of every global diagram of the
// promotion directories, and of the English tutorial's. OPENCLOSE's is
// recorded next to it, where the Japanese tutorial shows it, and
// 3_doors's among the formal diagrams of the English tutorial, which
// shows it; the others are test data.
var RecordedExpansions = []RecordedExpansion{
	{Diagram: "examples/csdfpromote/ATTEMPTS.puml", Expansion: "csdf/testdata/promote/ATTEMPTS.expanded.puml"},
	{Diagram: "examples/csdfpromote/MEMBERS.puml", Expansion: "csdf/testdata/promote/MEMBERS.expanded.puml"},
	{Diagram: "examples/csdfpromote/OPENCLOSE.puml", Expansion: "examples/csdfpromote/OPENCLOSE.expanded.puml"},
	{Diagram: "examples/csdfpromote/RECEIPTS.puml", Expansion: "csdf/testdata/promote/RECEIPTS.expanded.puml"},
	{Diagram: "csdf/testdata/promote/MODES.puml", Expansion: "csdf/testdata/promote/MODES.expanded.puml"},
	{Diagram: "docs/tutorial/en/diagrams/3_doors.puml", Expansion: "docs/tutorial/en/formal/3_doors_expanded.puml"},
}

// GlobalDiagrams is every global diagram of the promotion directories of the
// repository at repo: the .puml files directly in each that have a
// <<promote>> block, which no recorded expansion has. A directory that
// yields none is an error.
func GlobalDiagrams(repo string) ([]string, error) {
	var out []string
	for _, dir := range PromotionDirs {
		paths, err := filepath.Glob(filepath.Join(repo, dir, "*.puml"))
		if err != nil {
			return nil, err
		}
		n := len(out)
		for _, path := range paths {
			global, err := holdsDirectives(path)
			if err != nil {
				return nil, err
			}
			if global {
				out = append(out, path)
			}
		}
		if len(out) == n {
			return nil, fmt.Errorf("no global diagram in %s", dir)
		}
	}
	return out, nil
}

// holdsDirectives says whether the diagram at path has a <<promote>>
// block. The test of csdf reads the corpus, so this reads no syntax tree.
func holdsDirectives(path string) (bool, error) {
	bs, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	return strings.Contains(string(bs), "<<promote>>"), nil
}
