// Package csdfiremitcmd is the command csdfiremit (docs/GLUE_COMMANDS.md,
// Emitted models): it asks the glue of a diagram's language for the files
// of the diagram's model and writes them under a directory.
package csdfiremitcmd

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/compile"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

// Name is the command's name.
const Name = "csdfiremit"

// Summary is the line csdfhelp says the command in.
const Summary = "Writes the model of a diagram as source of its glue's language, a program exploring it and printing csdfirbmc's JSON report."

// Options are the command's.
type Options struct {
	Common *tools.CommonOptions
	// Glue names the glue, by -evaluator or -evaluator-module.
	Glue csdfbmc.GlueCommand
	// Out is the directory the files are written under.
	Out string
	// Diagram and Checks are the paths of the diagram and the checks data.
	Diagram, Checks string
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

// NewParseOptionsFunc parses the command's options.
func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet(Name, flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		o := &Options{}
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: %s [options] -evaluator CMD -o DIR DIAGRAM CHECKS

Writes the model of DIAGRAM, as csdfpromote -format json prints it, with the
checks data CHECKS (docs/GLUE_COMMANDS.md, Emitted models) under DIR, a
directory new or empty: the files the glue of the diagram's language
answers emit with, the model as source of that language and a program
running a driver that explores it, taking csdfirbmc's options of the
exploration it supports and printing csdfirbmc's JSON report. The files
are built with the language's own tools, outside puml-parallel.

CMD is the command line of a glue of the evaluator protocol whose
language is the one DIAGRAM records and which provides emit, or
-evaluator-module names it as the other tools take it; another glue, a
diagram recording no language, checks data csdfirbmc refuses and a DIR
that is not a directory new or empty are refused with exit 2, before the
glue is started when they can be.

Options:
`, Name)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ %[1]s -evaluator 'csdfglue-go defs.go' -o model printer.json checks.json
  $ (cd model && go build -o check .) && ./model/check --max-states 100000
`, Name)
		}
		var raw tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &raw)
		flags.StringVar(&o.Glue.Evaluator, "evaluator", "", "the command line of the glue of the diagram's language, providing emit")
		flags.StringVar(&o.Glue.EvaluatorModule, "evaluator-module", "", "the Python module (and its arguments) of such a glue, as csdfirbmc --evaluator-module names it")
		tools.DeclarePythonOption(flags, &o.Glue.Python)
		flags.StringVar(&o.Out, "o", "", "the directory the files are written under, new or empty")
		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("csdfiremitcmd.NewParseOptionsFunc: parse failed: %w", err)
		}
		common, err := tools.ValidateCommonOptions(&raw)
		if err != nil {
			return nil, fmt.Errorf("csdfiremitcmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		o.Common = common
		if common.Help || common.Version {
			return o, nil
		}
		switch {
		case !o.Glue.Given():
			return nil, errors.New("give the glue of the diagram's language by -evaluator CMD or -evaluator-module MODULE")
		case o.Glue.Evaluator != "" && o.Glue.EvaluatorModule != "":
			return nil, errors.New("give one of -evaluator and -evaluator-module")
		case o.Out == "":
			return nil, errors.New("give the directory the files are written under by -o DIR")
		case flags.NArg() != 2:
			return nil, fmt.Errorf("give DIAGRAM CHECKS, not %d argument(s)", flags.NArg())
		}
		o.Diagram, o.Checks = flags.Arg(0), flags.Arg(1)
		return o, nil
	}
}

// NewMainFunc writes the files of the model.
func NewMainFunc() cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}
		if err := emit(opts, inout); err != nil {
			return &tools.ExitStatusError{Status: 2, Message: err.Error()}
		}
		return nil
	}
}

func emit(opts *Options, inout *cli.ProcInout) error {
	diagram, err := os.ReadFile(opts.Diagram)
	if err != nil {
		return err
	}
	d, err := core.UnmarshalDiagram(diagram)
	if err != nil {
		return fmt.Errorf("%s: %w", opts.Diagram, err)
	}
	if d.Language == nil {
		return fmt.Errorf("%s records no language; the model is emitted by the glue of the diagram's language", opts.Diagram)
	}
	checksData, err := os.ReadFile(opts.Checks)
	if err != nil {
		return err
	}
	if _, err := checks.ReadData(checksData); err != nil {
		return fmt.Errorf("%s: %w", opts.Checks, err)
	}
	if err := newOrEmpty(opts.Out); err != nil {
		return err
	}
	c, err := csdfbmc.StartGlue(opts.Glue, inout.Env, inout.Stderr)
	if err != nil {
		return err
	}
	files, err := emitted(c, d.Language.Name, diagram, checksData)
	if err != nil {
		return err
	}
	return compile.WriteFiles(opts.Out, files)
}

// emitted are the files the glue c emits of diagram and checksData, the
// glue reading language; c is closed.
func emitted(c *glue.Client, language string, diagram, checksData []byte) (map[string][]byte, error) {
	if c.Language() != language {
		return nil, errors.Join(fmt.Errorf("the glue reads %s, not %s, the diagram's language", c.Language(), language), c.Close())
	}
	files, err := c.Emit(diagram, checksData)
	if err != nil {
		return nil, errors.Join(err, c.Close())
	}
	return files, c.Close()
}

// newOrEmpty refuses dir unless it does not exist or is an empty
// directory.
func newOrEmpty(dir string) error {
	entries, err := os.ReadDir(dir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil
	case err != nil:
		return fmt.Errorf("-o %s: %w; give a directory new or empty", dir, err)
	case len(entries) > 0:
		return fmt.Errorf("-o %s is not empty; give a directory new or empty", dir)
	}
	return nil
}
