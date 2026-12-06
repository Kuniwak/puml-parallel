package goglue

import (
	"fmt"
	"os"

	pumlparallel "github.com/Kuniwak/puml-parallel/v14"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/compile"
)

// NewBuilder is the builder of the glue of the files defs, building with
// the go command goCmd under the directory cache, its commands run in
// environ. The defs are compiled first, of no atom, so that an error in
// them is said before the glue answers; a path of defs that is no file is
// refused.
func NewBuilder(defs []string, goCmd, cache string, environ []string) (compile.Builder, error) {
	for _, p := range defs {
		if info, err := os.Stat(p); err != nil {
			return compile.Builder{}, err
		} else if info.IsDir() {
			return compile.Builder{}, fmt.Errorf("%s is a directory; DEFS are Go files of the package defs", p)
		}
	}
	b := compile.Builder{Go: goCmd, Cache: cache, Sources: pumlparallel.CheckerSources, ModulePath: pumlparallel.ModulePath,
		Environ: environ, Target: compile.Evaluator}
	if _, err := b.BuildEvaluator(compile.EvaluatorInputs{Defs: defs, Checks: compile.NoChecks}); err != nil {
		return compile.Builder{}, err
	}
	return b, nil
}
