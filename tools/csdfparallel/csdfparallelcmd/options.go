package csdfparallelcmd

import (
	"errors"
	"flag"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolglue"
)

type Options struct {
	Common *tools.CommonOptions
	Sync   []string
	Files  []string
	// Glue names the glue the composition reads and writes constructs
	// through.
	Glue gluelaunch.RenderingGlue
	// Args is the raw command line, kept to record the command that generated
	// the composed diagram.
	Args []string
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet("csdfparallel", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: csdfparallel [options] <file1.puml> [file2.puml] ...

Composes Composable State Diagrams in parallel following CSP interface parallel semantics.

A glue providing rendering is required, and its absence exits 2. The
operands' markers of the glue are read as the constructs they spell, an
operand recording another language is refused with exit 2, and every
construct of the composite is written as a marker of the glue, recording its
language (docs/NO_BUILTIN_SYNTAX.md).

Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdfparallel -evaluator-go a.puml
  $ csdfparallel -evaluator-go -sync 'insert;choose;drop' a.puml b.puml
  $ csdfparallel -evaluator-module csdfbmc.python_glue -sync 'insert;choose;drop' a.puml b.puml

See examples/csdfparallel/ for diagrams to run it on.
`)
		}

		var commonRawOpts tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &commonRawOpts)
		var glueRawOpts toolglue.GlueRawOptions
		toolglue.DeclareGlueOptions(flags, &glueRawOpts)
		syncFlag := flags.String("sync", "", "semicolon-separated list of the channels to synchronise on")

		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("csdfparallelcmd.NewParseOptionsFunc: parse failed: %w", err)
		}

		commonOpts, err := tools.ValidateCommonOptions(&commonRawOpts)
		if err != nil {
			return nil, fmt.Errorf("csdfparallelcmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		if commonOpts.Version {
			return &Options{Common: tools.CommonOptionsVersion}, nil
		}

		files := flags.Args()
		if len(files) < 1 {
			return nil, fmt.Errorf("csdfparallelcmd.NewParseOptionsFunc: too few arguments")
		}

		sync, err := tools.ParseChannels(*syncFlag)
		if err != nil {
			return nil, fmt.Errorf("csdfparallelcmd.NewParseOptionsFunc: -sync: %w", err)
		}

		glue, err := toolglue.ValidateGlueOptions(&glueRawOpts)
		if err != nil {
			return nil, fmt.Errorf("csdfparallelcmd.NewParseOptionsFunc: %w", err)
		}

		return &Options{
			Common: commonOpts,
			Glue:   glue,
			Sync:   sync,
			Files:  files,
			Args:   args,
		}, nil
	}
}
