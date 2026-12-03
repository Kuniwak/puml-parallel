package csdfparallelcmd

import (
	"errors"
	"flag"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

type Options struct {
	Common *tools.CommonOptions
	Sync   []string
	Files  []string
	// Glue names the glue the composition reads and writes constructs
	// through.
	Glue csdfbmc.RenderingGlue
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

Given a glue, the operands' markers of the glue are read as the constructs
they spell, an operand recording another language is refused with exit 2,
and every construct of the composite is written as a marker of the glue,
recording its language (docs/NO_BUILTIN_SYNTAX.md).
Without one, the builtins are written in the tools' own syntax, a marker is
an opaque atom, and the language the input records is carried through;
two operands recording different languages are refused with exit 2.

Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdfparallel a.puml
  $ csdfparallel -sync 'insert;choose;drop' a.puml b.puml
  $ csdfparallel -evaluator-go -sync 'insert;choose;drop' a.puml b.puml
`)
		}

		var commonRawOpts tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &commonRawOpts)
		var glueRawOpts tools.GlueRawOptions
		tools.DeclareGlueOptions(flags, &glueRawOpts)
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

		glue, err := tools.ValidateGlueOptions(&glueRawOpts)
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
