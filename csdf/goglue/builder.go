package goglue

import (
	"context"
	"fmt"
	"os"

	pumlparallel "github.com/Kuniwak/puml-parallel/v14"
	"github.com/Kuniwak/puml-parallel/v14/csdf/compile"
)

// CheckDEFS refuses a path of defs that is no file.
func CheckDEFS(defs []string) error {
	for _, p := range defs {
		if info, err := os.Stat(p); err != nil {
			return err
		} else if info.IsDir() {
			return fmt.Errorf("%s is a directory; DEFS are Go files of the package defs", p)
		}
	}
	return nil
}

// NewBuilder is the builder of the glue of the files defs (CheckDEFS),
// building with the go command goCmd under the directory cache, its
// commands run in environ. The defs are compiled first, of no atom, so
// that an error in them is said before the glue answers.
func NewBuilder(ctx context.Context, defs []string, goCmd, cache string, environ []string) (compile.Builder, error) {
	b := checkerBuilder()
	b.Go, b.Cache, b.Environ = goCmd, cache, environ
	if _, err := b.BuildEvaluator(ctx, compile.EvaluatorInputs{Defs: defs, Checks: compile.NoChecks}); err != nil {
		return compile.Builder{}, err
	}
	return b, nil
}

// checkerBuilder is the builder of evaluators of the checker's own
// sources, given no go command: what reads the files of the glue without
// building them needs no more.
func checkerBuilder() compile.Builder {
	return compile.Builder{Sources: pumlparallel.CheckerSources, ModulePath: pumlparallel.ModulePath, Target: compile.Evaluator}
}
