package diagramtest

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
)

// CorpusRoots are the directories, relative to the root of the repository,
// whose diagrams are valid: the tests that read every diagram walk them. A
// directory named invalid under one holds diagrams PlantUML refuses and is
// skipped.
var CorpusRoots = []string{"examples", "docs/tutorial", "csdf/testdata/promote"}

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

// PromotionDir is a directory of global diagrams and the directory their
// expansions are recorded in, both relative to the root of the repository.
type PromotionDir struct {
	Diagrams   string
	Expansions string
}

// PromotionDirs are the directories of the global diagrams the promotion
// tests expand. The expansions of the examples are test data, so they are
// recorded with the test data.
var PromotionDirs = []PromotionDir{
	{Diagrams: "examples/promote", Expansions: "csdf/testdata/promote"},
	{Diagrams: "csdf/testdata/promote", Expansions: "csdf/testdata/promote"},
}

// GlobalDiagram is a global diagram and the path its expansion is recorded
// at.
type GlobalDiagram struct {
	Path      string
	Expansion string
}

// GlobalDiagrams is every global diagram of the promotion directories of the
// repository at repo: the .puml files directly in each but the recorded
// expansions. A directory that yields none is an error.
func GlobalDiagrams(repo string) ([]GlobalDiagram, error) {
	var out []GlobalDiagram
	for _, dir := range PromotionDirs {
		paths, err := filepath.Glob(filepath.Join(repo, dir.Diagrams, "*.puml"))
		if err != nil {
			return nil, err
		}
		n := len(out)
		for _, path := range paths {
			if strings.HasSuffix(path, ".expanded.puml") {
				continue
			}
			name := strings.TrimSuffix(filepath.Base(path), ".puml") + ".expanded.puml"
			out = append(out, GlobalDiagram{Path: path, Expansion: filepath.Join(repo, dir.Expansions, name)})
		}
		if len(out) == n {
			return nil, fmt.Errorf("no global diagram in %s", dir.Diagrams)
		}
	}
	return out, nil
}
