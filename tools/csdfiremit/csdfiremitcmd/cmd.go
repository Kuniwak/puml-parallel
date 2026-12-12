// Package csdfiremitcmd is the command csdfiremit (docs/GLUE_COMMANDS.md,
// Emitted models): it asks the glue of a diagram's language for the files
// of the diagram's model and writes them under a directory.
package csdfiremitcmd

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/csdf/outdir"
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
	// Glues are the glues given by -evaluator LANG=CMD.
	Glues gluelaunch.GivenGlues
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
			fmt.Fprintf(w, `Usage: %s [options] [-evaluator LANG=CMD]... -o DIR DIAGRAM CHECKS

Writes the model of DIAGRAM, as csdfpromote -format json prints it, with the
checks data CHECKS (docs/GLUE_COMMANDS.md, Emitted models) under DIR, a
directory new or empty: the files the glue of the diagram's language
answers emit with, the model as source of that language and a program
running a driver that explores it, taking csdfirbmc's options of the
exploration it supports and printing csdfirbmc's JSON report. The files
are built with the language's own tools, outside puml-parallel.

The glue of the language DIAGRAM records, of the evaluator protocol
providing emit, is the one -evaluator gives for it, else csdfglue-LANG on
the PATH; a DIAGRAM recording no language takes the one glue given.
When the glue's command line is its command alone, csdfiremit asks it
--convention and names the file of that name in the current directory,
if any, to it as DEFS, saying so on standard error (docs/COMPILED_MODEL.md,
The file of the convention). A
glue given of another language only, a glue whose hello reports another
language, checks data csdfirbmc refuses and a DIR
that is not a directory new or empty are refused with exit 2, before the
glue is started when they can be.

Options:
`, Name)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ %[1]s -evaluator 'go=csdfglue-go defs.go' -o model printer.json checks.json
  $ (cd model && go build -o check .) && ./model/check --max-states 100000
`, Name)
		}
		var raw tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &raw)
		flags.Func("evaluator", "LANG=CMD: the command line of the glue of the language LANG the diagram records, providing emit (default: csdfglue-LANG on the PATH)", func(word string) error {
			return o.Glues.Evaluators.Give(word)
		})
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
	d, err := core.ReadDiagram(bytes.NewReader(diagram))
	if err != nil {
		return fmt.Errorf("%s: %w", opts.Diagram, err)
	}
	if err := d.RequireLanguage(); err != nil {
		return fmt.Errorf("%s: %w", opts.Diagram, err)
	}
	checksData, err := os.ReadFile(opts.Checks)
	if err != nil {
		return err
	}
	if _, err := checks.ReadData(bytes.NewReader(checksData)); err != nil {
		return fmt.Errorf("%s: %w", opts.Checks, err)
	}
	if err := outdir.NewOrEmpty(opts.Out); err != nil {
		return fmt.Errorf("-o %w", err)
	}
	glues, note, err := gluelaunch.WithConvention(opts.Glues, d.Language, inout.Env)
	if err != nil {
		return err
	}
	if note != "" {
		fmt.Fprintf(inout.Stderr, "%s: %s\n", Name, note)
	}
	c, closeGlue, err := gluelaunch.SoleClientOf(glues, d.Language, inout.Env, inout.Stderr)
	if err != nil {
		return err
	}
	files, err := c.Emit(diagram, checksData, "")
	if err != nil {
		return errors.Join(err, closeGlue())
	}
	if err := closeGlue(); err != nil {
		return err
	}
	return outdir.WriteFiles(opts.Out, files)
}
