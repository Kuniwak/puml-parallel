package csdftraceconvcmd

import (
	"errors"
	"flag"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolinput"
)

// Options are the parsed options of csdftraceconv.
type Options struct {
	Common *tools.CommonOptions
	Input  toolinput.FileInput
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet("csdftraceconv", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: csdftraceconv [options] [trace.tsv]

Writes a trace TSV, of version 1 or 2, as the trace JSON every tool reads
now, to standard output. A trace TSV of version 2 starts with the row
"csdf-trace" and "2"; one of version 1 starts with its header. Its events
are written as they are, ✓ as the end step, its refusals with the number
of events before them; its guard column, if any, is dropped with a
warning on standard error, a trace JSON recording events alone. A file argument, a "-" argument, and standard input are all
equivalent.

Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdftraceconv trace.tsv > trace.json
  $ for f in traces/*.tsv; do csdftraceconv "$f" > "${f%%.tsv}.json"; done
`)
		}

		var commonRawOpts tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &commonRawOpts)

		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("csdftraceconvcmd.NewParseOptionsFunc: parse failed: %w", err)
		}

		commonOpts, err := tools.ValidateCommonOptions(&commonRawOpts)
		if err != nil {
			return nil, fmt.Errorf("csdftraceconvcmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		if commonOpts.Version {
			return &Options{Common: tools.CommonOptionsVersion}, nil
		}

		in, err := toolinput.ValidateArgsAsInput(flags.Args(), inout)
		if err != nil {
			return nil, fmt.Errorf("csdftraceconvcmd.NewParseOptionsFunc: validate arguments failed: %w", err)
		}
		return &Options{Common: commonOpts, Input: in}, nil
	}
}
