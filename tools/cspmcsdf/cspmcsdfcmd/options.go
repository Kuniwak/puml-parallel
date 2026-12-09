package cspmcsdfcmd

import (
	"errors"
	"flag"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolinput"
)

// DefaultMaxStates is the most states a process may reach unless
// -max-states says otherwise.
const DefaultMaxStates = 10000

type Options struct {
	Common *tools.CommonOptions
	Bytes  []byte
	// Path is the path of the script read, "" for standard input.
	Path string
	// Process is the name of the process to write.
	Process   string
	MaxStates int
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet("cspmcsdf", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: cspmcsdf [options] <file.csp|-> <PROCESS>

Writes the process PROCESS a CSPm script defines as a Composable State Diagram,
so that the tools of this repository check it: against a diagram by
csdfrefinement, or composed with one by csdfparallel. The script is in the
fragment of CSPm without data that cspmparse reads (docs/CSPM.md): channels
that carry no value, and the operators STOP, SKIP, ->, [], |~|, ;, [| |],
[ || ], |||, \ and [[ <- ]] over them.

The process is explored by the operational semantics of CSP (Roscoe, The Theory
and Practice of Concurrency), as FDR explores it: a state for each process term
it reaches, labelled with the term in CSPm, the state of a name labelled with
the name; the marks of Creole a term may hold, the [[ of a renaming and a run of
underscores, are escaped by ~, so that PlantUML draws the term as written. A τ, of |~|, of ;, of a hiding or of a side of a parallel
terminating, is an edge on tau, and termination (✓) is the end edge, a ✓
beside another step out being a tau edge into the state SKIP; a term in
which a side of a parallel has terminated writes the side ✓. The definitions
the process refers to follow, in a note for the reader inside a CSDF-IGNORE
region. Refused: a name not defined, an event not declared, a channel CSDF
cannot name (tau, or a name with a prime), unguarded recursion, termination
from more than one state, which a CSDF cannot say, and more states than
-max-states.

Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ cspmcsdf path/to/file.csp P
  $ cspmcsdf - P < path/to/file.csp
  $ csdfrefinement -m t <(cspmcsdf spec.csp SPEC) impl.puml

See examples/cspmcsdf/ for a script, the commands run on it and what they print.
`)
		}

		var commonRawOpts tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &commonRawOpts)
		maxStates := flags.Int("max-states", DefaultMaxStates, "the most states the process may reach")

		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("cspmcsdfcmd.NewParseOptionsFunc: parse failed: %w", err)
		}

		commonOpts, err := tools.ValidateCommonOptions(&commonRawOpts)
		if err != nil {
			return nil, fmt.Errorf("cspmcsdfcmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		if commonOpts.Version {
			return &Options{Common: tools.CommonOptionsVersion}, nil
		}
		if *maxStates < 1 {
			return nil, fmt.Errorf("cspmcsdfcmd.NewParseOptionsFunc: -max-states is %d, and a process reaches one state at least", *maxStates)
		}

		rest := flags.Args()
		if len(rest) != 2 {
			return nil, fmt.Errorf("cspmcsdfcmd.NewParseOptionsFunc: want a script and the name of a process, got %d argument%s", len(rest), plural(len(rest)))
		}
		path, bs, err := toolinput.ValidateArgsAsFileInput(rest[:1], inout)
		if err != nil {
			return nil, fmt.Errorf("cspmcsdfcmd.NewParseOptionsFunc: validate arguments failed: %w", err)
		}
		return &Options{Common: commonOpts, Bytes: bs, Path: path, Process: rest[1], MaxStates: *maxStates}, nil
	}
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}
