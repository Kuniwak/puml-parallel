package csdfhidecmd

import (
	"errors"
	"flag"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolglue"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolinput"
)

type Options struct {
	Common   *tools.CommonOptions
	Channels []string
	Input    toolinput.FileInput
	// Glue names the glue the hiding reads and writes constructs through.
	Glue gluelaunch.RenderingGlue
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet("csdfhide", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: csdfhide [options] [file.puml|file.png]

Hides the given channels of a Composable State Diagram following CSP hiding
semantics (P \ {|c|}): every edge on a hidden channel becomes an internal tau
transition, whatever its fields; a hidden field is a value the tau chooses,
which the clauses still read by its name. The result is printed as PlantUML.
A file argument, a "-" argument, and standard input are all equivalent.

A glue providing rendering is required, and its absence exits 2. The
diagram's markers of the glue are read as the constructs they spell, a
diagram recording another language is refused with exit 2, and every
construct of the result, the ∃ of hiding among them, is written as a marker
of the glue, recording its language (docs/NO_BUILTIN_SYNTAX.md).

Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdfhide -evaluator-go -channels 'insert;drop' path/to/file.puml
  $ csdfhide -evaluator-module csdfbmc.python_glue -channels 'insert;drop' < path/to/file.puml
  $ csdfparallel -evaluator-go -sync 'sync' a.puml b.puml | csdfhide -evaluator-go -channels 'sync' -
`)
		}

		var commonRawOpts tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &commonRawOpts)
		var glueRawOpts toolglue.GlueRawOptions
		toolglue.DeclareGlueOptions(flags, &glueRawOpts)
		channelsFlag := flags.String("channels", "", "semicolon-separated list of the channels to hide")

		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("csdfhidecmd.NewParseOptionsFunc: parse failed: %w", err)
		}

		commonOpts, err := tools.ValidateCommonOptions(&commonRawOpts)
		if err != nil {
			return nil, fmt.Errorf("csdfhidecmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		if commonOpts.Version {
			return &Options{Common: tools.CommonOptionsVersion}, nil
		}

		in, err := toolinput.ValidateArgsAsInput(flags.Args(), inout)
		if err != nil {
			return nil, fmt.Errorf("csdfhidecmd.NewParseOptionsFunc: validate arguments failed: %w", err)
		}

		channels, err := tools.ParseChannels(*channelsFlag)
		if err != nil {
			return nil, fmt.Errorf("csdfhidecmd.NewParseOptionsFunc: -channels: %w", err)
		}

		glue, err := toolglue.ValidateGlueOptions(&glueRawOpts)
		if err != nil {
			return nil, fmt.Errorf("csdfhidecmd.NewParseOptionsFunc: %w", err)
		}

		return &Options{
			Common:   commonOpts,
			Glue:     glue,
			Channels: channels,
			Input:    in,
		}, nil
	}
}
