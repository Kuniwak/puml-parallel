package csdfrefusalscmd

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracesamp"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

// Options are the parsed options of csdfrefusals.
type Options struct {
	Common *tools.CommonOptions
	// Glue names the glue lifting the markers of a language other than go.
	Glue    csdfbmc.GlueCommand
	Diagram []byte
	// Traces are the trace TSVs as read; they are parsed by the main function.
	Traces []tools.FileInput
	Out    string
	// Match is how a trace event and an element of the alphabet are performed
	// by the edges of the diagram, as csdffailurechk -match takes it.
	Match tracechk.MatchName
	// Complement writes the minimal non-refusals instead of the maximal
	// refusals.
	Complement bool
	// Alphabet is where the alphabet comes from.
	Alphabet tracesamp.AlphabetSource
	// Count is the most files written per trace, 0 for no bound.
	Count int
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
`+tools.LiftUsage+`
Options:
`, usage)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdfrefusals -o f examples/csdfparallel/vending_machine.puml trace.tsv
  $ csdftracesamp -o t impl.puml | csdfrefusals -o f -traces - impl.puml | csdffailurechk -traces - spec.puml
  $ csdftracesamp -o t spec.puml | csdfrefusals -complement -o m -traces - spec.puml | csdffailurechk -expect absent -traces - impl.puml
`)
		}

		var out string
		flags.StringVar(&out, "o", "", "the directory the failure TSVs are written into, created if missing and required to be empty (required)")
		var match string
		flags.StringVar(&match, "match", string(tracechk.MatchNameExact), "how a trace event and an element of the alphabet are looked up in the diagram, as csdffailurechk -match: exact|prefix")
		var complement bool
		flags.BoolVar(&complement, "complement", false, "write the minimal non-refusals after each trace instead of its maximal refusals")
		var alphabet string
		flags.StringVar(&alphabet, "alphabet", "", "semicolon-separated elements of the alphabet refusals range over, each a channel or an event with fields")
		var alphabetTSV string
		flags.StringVar(&alphabetTSV, "alphabet-tsv", "", "a TSV of the elements of the alphabet under the header \"event\"; \"-\" for standard input")
		var count int
		flags.IntVar(&count, "count", 0, "the most failure TSVs written per trace, 0 for no bound")
		var traceList string
		tools.DeclareTraceListOption(flags, &traceList)

		var commonRawOpts tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &commonRawOpts)

		var glue csdfbmc.GlueCommand
		tools.DeclareLiftOptions(flags, &glue)
		tools.DeclarePythonOption(flags, &glue.Python)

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

		opts := &Options{Alphabet: tracesamp.FromDiagram(), Glue: glue, Common: commonOpts, Out: out, Complement: complement, Count: count}
		if opts.Out == "" {
			return nil, errors.New("csdfrefusalscmd.NewParseOptionsFunc: want -o DIR")
		}
		if opts.Count < 0 {
			return nil, fmt.Errorf("csdfrefusalscmd.NewParseOptionsFunc: -count %d: want 0 or more", opts.Count)
		}
		if opts.Match, err = tracechk.ParseMatchName(match); err != nil {
			return nil, fmt.Errorf("csdfrefusalscmd.NewParseOptionsFunc: %w", err)
		}

		rest := flags.Args()
		if len(rest) < 1 {
			return nil, errors.New("csdfrefusalscmd.NewParseOptionsFunc: want a diagram")
		}
		if alphabetTSV == "-" && (rest[0] == "-" || traceList == "-") {
			return nil, errors.New("csdfrefusalscmd.NewParseOptionsFunc: -alphabet-tsv cannot be read from standard input when the diagram or -traces is")
		}
		if tools.FlagGiven(flags, "alphabet") || tools.FlagGiven(flags, "alphabet-tsv") {
			entries, err := readAlphabet(alphabet, alphabetTSV, inout)
			if err != nil {
				return nil, fmt.Errorf("csdfrefusalscmd.NewParseOptionsFunc: %w", err)
			}
			opts.Alphabet = tracesamp.Given(entries)
		}
		if opts.Diagram, err = tools.ValidateArgsAsFilePath(rest[:1], inout); err != nil {
			return nil, fmt.Errorf("csdfrefusalscmd.NewParseOptionsFunc: validate arguments failed: %w", err)
		}
		if opts.Traces, err = tools.ReadTraceInputs(rest[0], rest[1:], traceList, inout); err != nil {
			return nil, fmt.Errorf("csdfrefusalscmd.NewParseOptionsFunc: %w", err)
		}
		return opts, nil
	}
}

// readAlphabet is the alphabet tracesamp.ParseAlphabet reads of list and of
// the TSV the path tsv names ("" for none, "-" for standard input), each
// element one a refuse cell can list.
func readAlphabet(list, tsv string, inout *cli.ProcInout) ([]tracesamp.Entry, error) {
	var r io.Reader
	if tsv != "" {
		bs, err := tools.ReadFileOrStdin(tsv, inout)
		if err != nil {
			return nil, fmt.Errorf("read -alphabet-tsv failed: %w", err)
		}
		r = bytes.NewReader(bs)
	}
	alphabet, err := tracesamp.ParseAlphabet(list, r)
	if err != nil {
		return nil, err
	}
	for _, e := range alphabet {
		if strings.Contains(e.Text, " ") {
			return nil, fmt.Errorf("%q holds a space, which a refuse cell separates its events with: give an element without one", e.Text)
		}
	}
	return alphabet, nil
}
