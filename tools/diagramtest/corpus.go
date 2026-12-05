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
var CorpusRoots = []string{"examples", "docs/tutorial"}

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
var PromotionDirs = []string{"examples/promote", "csdf/testdata/promote"}

// GlobalDiagrams is every global diagram of the promotion directories of the
// repository at repo: the .puml files directly in each but the recorded
// expansions. A directory that yields none is an error.
func GlobalDiagrams(repo string) ([]string, error) {
	var out []string
	for _, dir := range PromotionDirs {
		paths, err := filepath.Glob(filepath.Join(repo, dir, "*.puml"))
		if err != nil {
			return nil, err
		}
		n := len(out)
		for _, path := range paths {
			if !strings.HasSuffix(path, ".expanded.puml") {
				out = append(out, path)
			}
		}
		if len(out) == n {
			return nil, fmt.Errorf("no global diagram in %s", dir)
		}
	}
	return out, nil
}
