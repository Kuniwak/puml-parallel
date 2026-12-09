package cspmparsecmd

import (
	"errors"
	"flag"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolinput"
)

type Options struct {
	Common *tools.CommonOptions
	Bytes  []byte
	// Path is the path of the file read, "" for standard input.
	Path string
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet("cspmparse", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: cspmparse [options] [file.csp]

Parses a CSPm script, the machine-readable CSP of FDR, in the fragment without
data (docs/CSPM.md), and prints its syntax tree as JSON ("kind":
"cspm-syntax-tree", version 1): every declaration in the order written -
channels, definitions and assertions - each expression a tagged union by its
"kind", each element with its line and column (1-based, the column counted in
code points). Nothing of the meaning is read: a name is not resolved and an
assertion is not checked. Comments and whitespace are not kept.
A file argument, a "-" argument, and standard input are all equivalent.

Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ cspmparse path/to/file.csp
  $ cspmparse < path/to/file.csp

See examples/cspmcsdf/ for a script, the commands run on it and what they print.
`)
		}

		var commonRawOpts tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &commonRawOpts)

		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("cspmparsecmd.NewParseOptionsFunc: parse failed: %w", err)
		}

		commonOpts, err := tools.ValidateCommonOptions(&commonRawOpts)
		if err != nil {
			return nil, fmt.Errorf("cspmparsecmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		if commonOpts.Version {
			return &Options{Common: tools.CommonOptionsVersion}, nil
		}

		path, bs, err := toolinput.ValidateArgsAsFileInput(flags.Args(), inout)
		if err != nil {
			return nil, fmt.Errorf("cspmparsecmd.NewParseOptionsFunc: validate arguments failed: %w", err)
		}
		return &Options{Common: commonOpts, Bytes: bs, Path: path}, nil
	}
}
