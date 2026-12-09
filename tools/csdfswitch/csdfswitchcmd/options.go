package csdfswitchcmd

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
	// Representation is the representation to print the diagram in.
	Representation string
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet("csdfswitch", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: csdfswitch -representation NAME [options] [file.puml|file.png]

Prints a Composable State Diagram declaring representations (' CSDF-
REPRESENTATIONS; docs/REPRESENTATIONS.md) in the representation NAME alone:
a diagram of one representation, which every other tool reads. Each label
with clauses holds its event and the segment of NAME; a directive of NAME is
printed without the name, and the CSDF-REPRESENTATIONS line and a directive
of another representation are left blank; every other line is printed as
written, so that a line keeps its number. An edge with clauses that writes
none in NAME is refused, and so are a NAME the diagram does not declare and
a diagram declaring no representations.
A file argument, a "-" argument, and standard input are all equivalent.

Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdfswitch -representation python path/to/file.puml > formal.puml
  $ csdfswitch -representation ja < path/to/file.puml > prose.puml

See examples/csdfswitch/ for a diagram, the commands run on it and what they print.
`)
		}

		var commonRawOpts tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &commonRawOpts)
		representation := flags.String("representation", "", "the representation to print the diagram in (required)")

		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("csdfswitchcmd.NewParseOptionsFunc: parse failed: %w", err)
		}

		commonOpts, err := tools.ValidateCommonOptions(&commonRawOpts)
		if err != nil {
			return nil, fmt.Errorf("csdfswitchcmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		if commonOpts.Version {
			return &Options{Common: tools.CommonOptionsVersion}, nil
		}
		if *representation == "" {
			return nil, errors.New("csdfswitchcmd.NewParseOptionsFunc: -representation is required")
		}

		path, bs, err := toolinput.ValidateArgsAsFileInput(flags.Args(), inout)
		if err != nil {
			return nil, fmt.Errorf("csdfswitchcmd.NewParseOptionsFunc: validate arguments failed: %w", err)
		}
		return &Options{Common: commonOpts, Bytes: bs, Path: path, Representation: *representation}, nil
	}
}
