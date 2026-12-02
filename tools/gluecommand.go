package tools

import (
	"fmt"
	"os/exec"

	"github.com/Kuniwak/puml-parallel/v11/cli"
	"github.com/Kuniwak/puml-parallel/v11/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v11/csdfbmc"
)

// GlueCommand names a glue of the evaluator protocol to start: Evaluator
// its command line, or EvaluatorModule a Python module of a glue and its
// arguments, run from the embedded sources as csdfbmc runs them, with
// Python as its interpreter when named.
type GlueCommand struct {
	Evaluator       string
	EvaluatorModule string
	Python          string
}

// StartGlueCommand starts the glue g names, its errors on the tool's
// standard error.
func StartGlueCommand(g GlueCommand, inout *cli.ProcInout) (*glue.Client, error) {
	if g.Evaluator != "" {
		c, err := glue.StartCommandLine(g.Evaluator, inout.Stderr)
		if err != nil {
			return nil, fmt.Errorf("-evaluator: %w", err)
		}
		return c, nil
	}
	words, err := glue.SplitCommand(g.EvaluatorModule)
	if err != nil || len(words) == 0 {
		return nil, fmt.Errorf("-evaluator-module expects MODULE [ARGS...], not %q", g.EvaluatorModule)
	}
	python, err := csdfbmc.Interpreter(g.Python, inout.Env)
	if err != nil {
		return nil, fmt.Errorf("-evaluator-module: %w", err)
	}
	dir, err := csdfbmc.Materialize(csdfbmc.CacheRoot(inout.Env))
	if err != nil {
		return nil, fmt.Errorf("-evaluator-module: %w", err)
	}
	cmd := exec.Command(python, csdfbmc.ModuleArgs(dir, csdfbmc.ModuleServe, words...)...)
	cmd.Stderr = inout.Stderr
	c, err := glue.Start(cmd)
	if err != nil {
		return nil, fmt.Errorf("-evaluator-module: %w", err)
	}
	return c, nil
}
