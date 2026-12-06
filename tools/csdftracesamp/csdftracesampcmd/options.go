package csdftracesampcmd

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracesamp"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

// defaultRandomCount is the walks random takes when -count is not given.
const defaultRandomCount = 100

type Options struct {
	Common *tools.CommonOptions
	// Glue names the glue lifting the markers of a language other than go.
	Glue     csdfbmc.GlueCommand
	Diagram  []byte
	Out      string
	Strategy tracesamp.Strategy
	Depth    int
	// Count is the most samples written, 0 for no bound; for random, also
	// the walks taken.
	Count int
	// Seed is the seed of random's walks; nil when one is to be drawn.
	Seed *int64
	// Weights are the weights of channels for random; nil when none is given.
	Weights  map[string]float64
	Distinct tracesamp.Distinct
	// Match is how a trace event is performed by the edges of the diagram,
	// as csdftracechk -match takes it.
	Match tracechk.MatchName
	// Complement writes the structurally minimal non-traces after the samples
	// instead.
	Complement bool
	// Alphabet is where the alphabet comes from.
	Alphabet tracesamp.AlphabetSource
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet("csdftracesamp", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: csdftracesamp -o DIR [options] [diagram.puml|diagram.png|-]

Writes samples of the traces of the Composable State Diagram, for checking
refinement by hand. The diagram is read as csdftracechk reads it: every
guard is taken as true, tau steps are silent, and a trace event is performed
by the edges -match matches it with (exact by default, or prefix). The
samples are therefore traces of the diagram's structure; whether the diagram
has them in fact is csdftracechk's business. A trace's state set is the set
of states the diagram may be in after it, so traces are distinct sequences
however nondeterministic the diagram is.

Each sample is written into DIR, created if missing and required to be
empty, as a trace TSV t000001.tsv, t000002.tsv, ... in the order it is
found: the header "event", then one event per row. An event stands for the
edges of its shape, its channel with a field of each direction in order, and
is spelled after the first such edge, its fields named as csdfevents -fields
names them (insert?coin). The empty trace is a sample too, a TSV of the
header alone. Standard output is a TSV with the header "path" listing the
files, which csdftracechk -traces reads. Writing stops quietly, exit status
0, when standard output is closed, as by head.

-strategy says which traces are visited and in which order:

  bfs     every trace of at most -depth events, shorter ones first (default)
  dfs     every trace of at most -depth events, a trace before the ones it
          begins
  random  -count random walks from the start of at most -depth steps, each
          step taking one of the events the state set can perform, as
          likely as the weight of its channel; a walk's sample is the trace
          it ends with

In bfs and dfs the events after a trace are taken in sorted order. A
random walk ends early where no event of a positive weight is enabled.
-seed gives the seed; without it, one is drawn and written to standard
error as "seed: N". -weight-tsv gives the weights in csdfirbmc's
--weight-tsv format: a line per channel, its name and a finite weight of 0
or more, separated by a tab, no header (1 for the others; a channel no edge
is on is refused).

-distinct says which visited traces are samples:

  trace     every distinct trace (default)
  stateset  the first trace visited of every distinct state set; the traces
            beginning with a later trace of a state set already visited are
            not visited, so the samples cover every state set reachable within
            -depth and the walk ends however large -depth is

-count bounds the samples written (0, the default for bfs and dfs, for no
bound); random needs a positive one and takes 100 by default.

-complement writes instead the structurally minimal non-traces after the
samples: s·a for each sample s and each element a of the alphabet that no
state of s's state set has an edge -match matches a with. A guard only
removes edges, so s·a is a non-trace of the diagram whatever its clauses; it
is minimal only structurally, as the clauses may already rule out s or a
prefix of it. An element is written as a trace event is, and a sample ends
in it as written: under -match exact a channel alone stands for the edges of
its channel with no field, under -match prefix for every edge of its
channel. -alphabet gives elements separated by semicolons, and -alphabet-tsv
a single-column TSV of the column "event", an element per row, read as CSV
with a tab delimiter ("-" for standard input unless the diagram is read from
it); both may be given and are joined, and an alphabet given with no element
is refused. Without either the alphabet is the diagram's events, an event
per shape named as csdfevents -fields names them, so only events the diagram
has elsewhere are found; csdfevents -fields -format tsv over the diagrams to
compare gives a fuller one.

For refinement of spec by impl, the samples of impl are to be traces of
spec, checked by csdftracechk, and the complement samples of spec are not to
be traces of impl, checked by csdftracechk -expect absent, both with the
-match the samples were taken under. In either, exit status 1 is a
counterexample to refinement whatever the clauses.

The diagram may be "-" or absent for standard input.

`+tools.LiftUsage+`
Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdftracesamp -o t examples/csdfparallel/vending_machine.puml
  $ csdftracesamp -o t -distinct stateset -depth 20 examples/csdfparallel/vending_machine.puml
  $ csdftracesamp -o t -strategy random -count 20 -seed 1 examples/csdfparallel/vending_machine.puml
  $ csdftracesamp -o t impl.puml | csdftracechk -traces - spec.puml
  $ csdfevents -fields -format tsv spec.puml impl.puml | csdftracesamp -complement -alphabet-tsv - -o n spec.puml | csdftracechk -expect absent -traces - impl.puml
`)
		}

		var out string
		flags.StringVar(&out, "o", "", "the directory the trace TSVs are written into, created if missing and required to be empty (required)")
		var strategy string
		flags.StringVar(&strategy, "strategy", string(tracesamp.StrategyBFS), "which traces are visited, in which order: bfs|dfs|random")
		var depth int
		flags.IntVar(&depth, "depth", 10, "the most events of a trace visited")
		var count int
		flags.IntVar(&count, "count", 0, "the most samples written, 0 for no bound; for random, also the walks taken (default 100 for random)")
		var seed int64
		flags.Int64Var(&seed, "seed", 0, "the seed of the random walks (default: drawn and written to standard error)")
		var weightTSV string
		flags.StringVar(&weightTSV, "weight-tsv", "", "the weights of channels for the random walks: a line per channel, its name and a finite weight of 0 or more, separated by a tab")
		var distinct string
		flags.StringVar(&distinct, "distinct", "trace", "which visited traces are samples: trace|stateset")
		var match string
		flags.StringVar(&match, "match", string(tracechk.MatchNameExact), "how a trace event is looked up in the diagram, as csdftracechk -match: exact|prefix")
		var complement bool
		flags.BoolVar(&complement, "complement", false, "write the structurally minimal non-traces after the samples against the alphabet instead")
		var alphabet string
		flags.StringVar(&alphabet, "alphabet", "", "semicolon-separated elements of the alphabet of -complement, each a channel or an event with fields")
		var alphabetTSV string
		flags.StringVar(&alphabetTSV, "alphabet-tsv", "", "a TSV of the elements of the alphabet of -complement under the header \"event\"; \"-\" for standard input")

		var commonRawOpts tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &commonRawOpts)

		var glue csdfbmc.GlueCommand
		tools.DeclareLiftOptions(flags, &glue)
		tools.DeclarePythonOption(flags, &glue.Python)

		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("csdftracesampcmd.NewParseOptionsFunc: parse failed: %w", err)
		}

		commonOpts, err := tools.ValidateCommonOptions(&commonRawOpts)
		if err != nil {
			return nil, fmt.Errorf("csdftracesampcmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		if commonOpts.Version {
			return &Options{Common: tools.CommonOptionsVersion}, nil
		}

		opts := &Options{Alphabet: tracesamp.FromDiagram(), Glue: glue, Common: commonOpts, Out: out, Depth: depth, Count: count, Complement: complement}
		if err := validate(opts, flags, strategy, distinct); err != nil {
			return nil, fmt.Errorf("csdftracesampcmd.NewParseOptionsFunc: %w", err)
		}
		if opts.Match, err = tracechk.ParseMatchName(match); err != nil {
			return nil, fmt.Errorf("csdftracesampcmd.NewParseOptionsFunc: %w", err)
		}
		if tools.FlagGiven(flags, "seed") {
			opts.Seed = &seed
		}
		if weightTSV != "" {
			if opts.Weights, err = readWeights(weightTSV); err != nil {
				return nil, fmt.Errorf("csdftracesampcmd.NewParseOptionsFunc: %w", err)
			}
		}

		rest := flags.Args()
		if len(rest) > 1 {
			return nil, errors.New("csdftracesampcmd.NewParseOptionsFunc: want at most one diagram")
		}
		diagramFromStdin := len(rest) == 0 || rest[0] == "-"
		if alphabetTSV == "-" && diagramFromStdin {
			return nil, errors.New("csdftracesampcmd.NewParseOptionsFunc: the diagram and -alphabet-tsv cannot both be read from standard input")
		}
		if tools.FlagGiven(flags, "alphabet") || tools.FlagGiven(flags, "alphabet-tsv") {
			entries, err := readAlphabet(alphabet, alphabetTSV, inout)
			if err != nil {
				return nil, fmt.Errorf("csdftracesampcmd.NewParseOptionsFunc: %w", err)
			}
			opts.Alphabet = tracesamp.Given(entries)
		}
		if opts.Diagram, err = tools.ValidateArgsAsFilePath(rest, inout); err != nil {
			return nil, fmt.Errorf("csdftracesampcmd.NewParseOptionsFunc: validate arguments failed: %w", err)
		}
		return opts, nil
	}
}

// validate checks the options given together, filling in opts.Strategy,
// opts.Distinct and random's default count.
func validate(opts *Options, flags *flag.FlagSet, strategy, distinct string) error {
	if opts.Out == "" {
		return errors.New("want -o DIR")
	}
	st, err := tracesamp.ParseStrategy(strategy)
	if err != nil {
		return err
	}
	opts.Strategy = st
	d, err := tracesamp.ParseDistinct(distinct)
	if err != nil {
		return err
	}
	opts.Distinct = d
	if opts.Depth < 0 {
		return fmt.Errorf("-depth %d: want 0 or more", opts.Depth)
	}
	if opts.Count < 0 {
		return fmt.Errorf("-count %d: want 0 or more", opts.Count)
	}
	if opts.Strategy == tracesamp.StrategyRandom {
		if !tools.FlagGiven(flags, "count") {
			opts.Count = defaultRandomCount
		}
		if opts.Count == 0 {
			return errors.New("-strategy random needs a positive -count")
		}
	} else {
		for _, name := range []string{"seed", "weight-tsv"} {
			if tools.FlagGiven(flags, name) {
				return fmt.Errorf("-%s needs -strategy random", name)
			}
		}
	}
	if !opts.Complement {
		for _, name := range []string{"alphabet", "alphabet-tsv"} {
			if tools.FlagGiven(flags, name) {
				return fmt.Errorf("-%s needs -complement", name)
			}
		}
	}
	return nil
}

func readWeights(path string) (map[string]float64, error) {
	bs, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read -weight-tsv failed: %w", err)
	}
	weights, err := tracesamp.ReadWeights(bytes.NewReader(bs))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return weights, nil
}

// readAlphabet is the alphabet tracesamp.ParseAlphabet reads of list and of
// the TSV the path tsv names ("" for none, "-" for standard input).
func readAlphabet(list, tsv string, inout *cli.ProcInout) ([]tracesamp.Entry, error) {
	var r io.Reader
	if tsv != "" {
		bs, err := tools.ReadFileOrStdin(tsv, inout)
		if err != nil {
			return nil, fmt.Errorf("read -alphabet-tsv failed: %w", err)
		}
		r = bytes.NewReader(bs)
	}
	return tracesamp.ParseAlphabet(list, r)
}
