package csdfbmc

import (
	"fmt"
	"io"
	"os/exec"

	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/gomarkers"
	"github.com/Kuniwak/puml-parallel/v11/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v11/csdf/rendering"
)

// GlueCommand names a glue of the evaluator protocol to start: Evaluator
// its command line, or EvaluatorModule a Python module of a glue and its
// arguments, run from the embedded sources, with Python as its interpreter
// when named.
type GlueCommand struct {
	Evaluator       string
	EvaluatorModule string
	Python          string
}

// Given says whether g names a glue.
func (g GlueCommand) Given() bool { return g.Evaluator != "" || g.EvaluatorModule != "" }

// StartGlue starts the glue g names, reading the environment by env, its
// standard error written to stderr.
func StartGlue(g GlueCommand, env func(string) string, stderr io.Writer) (*glue.Client, error) {
	if g.Evaluator != "" {
		c, err := glue.StartCommandLine(g.Evaluator, stderr)
		if err != nil {
			return nil, fmt.Errorf("-evaluator: %w", err)
		}
		return c, nil
	}
	words, err := glue.SplitCommand(g.EvaluatorModule)
	if err != nil || len(words) == 0 {
		return nil, fmt.Errorf("-evaluator-module expects MODULE [ARGS...], not %q", g.EvaluatorModule)
	}
	python, err := Interpreter(g.Python, env)
	if err != nil {
		return nil, fmt.Errorf("-evaluator-module: %w", err)
	}
	dir, err := Materialize(CacheRoot(env))
	if err != nil {
		return nil, fmt.Errorf("-evaluator-module: %w", err)
	}
	cmd := exec.Command(python, ModuleArgs(dir, ModuleServe, words...)...)
	cmd.Stderr = stderr
	c, err := glue.Start(cmd)
	if err != nil {
		return nil, fmt.Errorf("-evaluator-module: %w", err)
	}
	return c, nil
}

// RenderingGlue names the glue a composing tool reads and spells
// constructs through (docs/NO_BUILTIN_SYNTAX.md): Go the Go glue, its
// static table in-process, or Command a glue of the evaluator protocol
// providing rendering; naming neither, none.
type RenderingGlue struct {
	Go      bool
	Command GlueCommand
}

// Given says whether r names a glue.
func (r RenderingGlue) Given() bool { return r.Go || r.Command.Given() }

// Composing is how a tool composes through the glue r names, started as
// StartGlue starts it, or without a glue when r names none; close ends the
// glue.
func Composing(r RenderingGlue, env func(string) string, stderr io.Writer) (c rendering.Composing, close func() error, err error) {
	switch {
	case r.Go:
		return rendering.ComposingWith(gomarkers.Glue{}), func() error { return nil }, nil
	case r.Command.Given():
		client, err := StartGlue(r.Command, env, stderr)
		if err != nil {
			return rendering.Composing{}, nil, err
		}
		g, err := client.Rendering()
		if err != nil {
			client.Close()
			return rendering.Composing{}, nil, err
		}
		return rendering.ComposingWith(g), client.Close, nil
	}
	return rendering.ComposingWithoutGlue, func() error { return nil }, nil
}
