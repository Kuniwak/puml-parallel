package csdfbmc

import (
	"errors"
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rewrite"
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
	root, err := CacheRoot(env, "CSDFBMC_CACHE")
	if err != nil {
		return nil, fmt.Errorf("-evaluator-module: %w", err)
	}
	cmd, err := ModuleCommand(python, root, ModuleServe, words...)
	if err != nil {
		return nil, fmt.Errorf("-evaluator-module: %w", err)
	}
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

// Rewrite is source rewritten through the rendering of the glue r names
// (rewrite.Rewrite): the Go glue's table in-process, or a glue command
// started as StartGlue starts it. No glue, one that does not start or
// provides no rendering, and a diagram it cannot rewrite are a
// *rendering.Error.
func Rewrite(r RenderingGlue, env func(string) string, stderr io.Writer, source string) (string, error) {
	if r.Go {
		return rewrite.Rewrite(source, gomarkers.Glue{}, gomarkers.Reads)
	}
	if !r.Command.Given() {
		return "", &rendering.Error{Err: errors.New("-rewrite needs a glue providing rendering: give -evaluator-go, -evaluator or -evaluator-module")}
	}
	client, err := StartGlue(r.Command, env, stderr)
	if err != nil {
		return "", &rendering.Error{Err: err}
	}
	defer client.Close()
	g, err := client.Rendering()
	if err != nil {
		return "", &rendering.Error{Err: err}
	}
	return rewrite.Rewrite(source, g, g.Reads())
}

// Rendering is the rendering of the glue r names: the Go glue's table
// in-process, or the glue command started as StartGlue starts it; close
// ends the glue. r naming no glue, or one providing no rendering, is an
// error.
func Rendering(r RenderingGlue, env func(string) string, stderr io.Writer) (g rendering.Glue, close func() error, err error) {
	switch {
	case r.Go:
		return gomarkers.Glue{}, func() error { return nil }, nil
	case r.Command.Given():
		client, err := StartGlue(r.Command, env, stderr)
		if err != nil {
			return nil, nil, err
		}
		g, err := client.Rendering()
		if err != nil {
			client.Close()
			return nil, nil, err
		}
		return g, client.Close, nil
	}
	return nil, nil, errors.New("composing needs a glue providing the service rendering: give -evaluator-go, -evaluator or -evaluator-module")
}

// Composing is how a tool composes through the glue r names, its
// rendering as Rendering gives it; close ends the glue.
func Composing(r RenderingGlue, env func(string) string, stderr io.Writer) (c rendering.Composing, close func() error, err error) {
	g, close, err := Rendering(r, env, stderr)
	if err != nil {
		return rendering.Composing{}, nil, err
	}
	return rendering.ComposingWith(g), close, nil
}
