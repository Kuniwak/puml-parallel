// Package toolglue is the options naming the glue a tool reads and writes a
// diagram's constructs through, and the starting of that glue: the evaluator
// and lift options, and the checks the checker reads through the glue.
package toolglue

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
)

// GlueOptions name a glue as a tool's options do: Line the command line of
// a glue, or Module a Python module of a glue and its arguments, run from
// the embedded sources as csdfirbmc runs them, with Python as its interpreter
// when named. LineFlag and ModuleFlag are the options' names, which the
// errors say.
type GlueOptions struct {
	Line, Module, Python string
	LineFlag, ModuleFlag string
}

// StartGlue starts the glue o names, its standard error the tool's.
func StartGlue(o GlueOptions, inout *cli.ProcInout) (*protocol.Client, error) {
	if o.Line != "" {
		c, err := protocol.StartCommandLine(o.Line, inout.Stderr)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", o.LineFlag, err)
		}
		return c, nil
	}
	words, err := protocol.SplitCommand(o.Module)
	if err != nil || len(words) == 0 {
		return nil, fmt.Errorf("%s expects MODULE [ARGS...], not %q", o.ModuleFlag, o.Module)
	}
	python, err := gluelaunch.Interpreter(o.Python, inout.Env)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", o.ModuleFlag, err)
	}
	root, err := gluelaunch.CacheRoot(inout.Env, "CSDFBMC_CACHE")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", o.ModuleFlag, err)
	}
	cmd, err := gluelaunch.ModuleCommand(python, root, csdfbmc.ModuleServe, words...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", o.ModuleFlag, err)
	}
	cmd.Stderr = inout.Stderr
	c, err := protocol.Start(cmd)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", o.ModuleFlag, err)
	}
	return c, nil
}
