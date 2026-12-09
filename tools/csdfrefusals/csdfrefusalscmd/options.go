package csdfrefusalscmd

import (
	"errors"
	"flag"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/csdf/refusals"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracesamp"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolglue"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolinput"
)

// Options are the parsed options of csdfrefusals.
type Options struct {
	Common *tools.CommonOptions
	// Glue names the glue lifting the markers of a language other than go.
	Glue    gluelaunch.GivenGlues
	Diagram toolinput.FileInput
	// Traces are the trace TSVs as read; they are parsed by the main function.
	Traces []toolinput.FileInput
	Out    string
	// Kind is which sets are written: the maximal refusals, or under
	// -complement the minimal non-refusals.
	Kind refusals.Kind
	// Alphabet is where the alphabet comes from.
	Alphabet tracesamp.AlphabetSource
	// Count is the most files written per trace, which -count 0 leaves
	// unbounded.
	Count refusals.Bound
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet("csdfrefusals", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `%s
`+toolglue.LiftUsage+`
Options:
`, usage)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdfrefusals -o f examples/csdfparallel/vending_machine.puml trace.tsv
  $ csdftracesamp -o t impl.puml | csdfrefusals -o f -traces - impl.puml | csdffailurechk -traces - spec.puml
  $ csdftracesamp -o t spec.puml | csdfrefusals -complement -o m -traces - spec.puml | csdffailurechk -expect absent -traces - impl.puml

See examples/csdftracechk/ for a specification, implementations of it, the
checks run on them and what they print.
`)
		}

		var out string
		flags.StringVar(&out, "o", "", "the directory the failure TSVs are written into, created if missing and required to be empty (required)")
		var complement bool
		flags.BoolVar(&complement, "complement", false, "write the minimal non-refusals after each trace instead of its maximal refusals")
		var alphabet toolinput.AlphabetRaw
		toolinput.DeclareAlphabetOptions(flags, &alphabet, " refusals range over")
		var count int
		flags.IntVar(&count, "count", 0, "the most failure TSVs written per trace, 0 for no bound")
		var traceList string
		toolinput.DeclareTraceListOption(flags, &traceList)

		var commonRawOpts tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &commonRawOpts)

		var glue gluelaunch.GivenGlues
		toolglue.DeclareLiftOptions(flags, &glue)
		toolglue.DeclarePythonOption(flags, &glue.Python)

		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("csdfrefusalscmd.NewParseOptionsFunc: parse failed: %w", err)
		}

		commonOpts, err := tools.ValidateCommonOptions(&commonRawOpts)
		if err != nil {
			return nil, fmt.Errorf("csdfrefusalscmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		if commonOpts.Version {
			return &Options{Common: tools.CommonOptionsVersion}, nil
		}

		opts := &Options{Glue: glue, Common: commonOpts, Out: out, Kind: refusals.Maximal, Count: countBound(count)}
		if complement {
			opts.Kind = refusals.Complement
		}
		if opts.Out == "" {
			return nil, errors.New("csdfrefusalscmd.NewParseOptionsFunc: want -o DIR")
		}
		if count < 0 {
			return nil, fmt.Errorf("csdfrefusalscmd.NewParseOptionsFunc: -count %d: want 0 or more", count)
		}

		rest := flags.Args()
		if len(rest) < 1 {
			return nil, errors.New("csdfrefusalscmd.NewParseOptionsFunc: want a diagram")
		}
		if alphabet.TSVFromStdin() && (rest[0] == "-" || traceList == "-") {
			return nil, errors.New("csdfrefusalscmd.NewParseOptionsFunc: -alphabet-tsv cannot be read from standard input when the diagram or -traces is")
		}
		if opts.Alphabet, err = toolinput.ReadAlphabet(flags, &alphabet, inout); err != nil {
			return nil, fmt.Errorf("csdfrefusalscmd.NewParseOptionsFunc: %w", err)
		}
		if given, ok := opts.Alphabet.GivenEntries(); ok {
			if err := refusals.ValidAlphabet(given); err != nil {
				return nil, fmt.Errorf("csdfrefusalscmd.NewParseOptionsFunc: %w", err)
			}
		}
		if opts.Diagram, err = toolinput.ValidateArgsAsInput(rest[:1], inout); err != nil {
			return nil, fmt.Errorf("csdfrefusalscmd.NewParseOptionsFunc: validate arguments failed: %w", err)
		}
		if opts.Traces, err = toolinput.ReadTraceInputs(rest[0], rest[1:], traceList, inout); err != nil {
			return nil, fmt.Errorf("csdfrefusalscmd.NewParseOptionsFunc: %w", err)
		}
		return opts, nil
	}
}

// countBound is the Bound -count gives: count files a trace, 0 for no bound.
func countBound(count int) refusals.Bound {
	if count == 0 {
		return refusals.Unbounded()
	}
	return refusals.AtMost(count)
}
