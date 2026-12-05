package csdfcoverselectcmd

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"math"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/cover"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

type Options struct {
	Common   *tools.CommonOptions
	Rows     []cover.Row
	Universe []cover.Key
	Weights  cover.Weights
	// Limit is the most candidates to choose.
	Limit int
	JSON  bool
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet("csdfcoverselect", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: csdfcoverselect [options] [rows.jsonl]

Selects, within a budget, the candidates (test cases, say) that cover the
most weight of coverage items, one at a time: each covers the most weight
not yet covered, ties broken by the candidate's name, until none adds weight.

The input is CSDF-COVER, JSON Lines each saying that a candidate covers an
item of a criterion, with an optional weight of the item:

  {"candidate": "t1.tsv", "criterion": "edge", "item": "s0 -> s1", "weight": 2}

csdfircover traces prints it; rows from anywhere else, joined by cat or jq,
add criteria of their own. An item weighs its rows' "weight" when given,
else its criterion's in -weights, else 1; a weight is positive, and rows
giving one item two weights are refused. The objective is the sum of the weights of the items covered.

It prints the candidates chosen as TSV, "rank", "candidate" and "gain" (the
weight it added), and on stderr per criterion the items covered out of the
universe, -universe's items and the items covered.

A file argument, a "-" argument, and standard input are all equivalent.

Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdfcoverselect -budget 60 rows.jsonl
  $ cat rows.jsonl mine.jsonl | csdfcoverselect -weights weights.json -universe universe.jsonl
`)
		}

		var commonRawOpts tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &commonRawOpts)
		universe := flags.String("universe", "", "the items to count coverage against, as JSON Lines of {\"criterion\", \"item\"}")
		weights := flags.String("weights", "", "the weight of each criterion's items, as a JSON object of criterion to number")
		budget := flags.Int("budget", 0, "the most candidates to choose (0: no limit)")
		asJSON := flags.Bool("json", false, "print each choice, with the items it covered first, as JSON Lines")

		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &Options{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("csdfcoverselectcmd.NewParseOptionsFunc: parse failed: %w", err)
		}

		commonOpts, err := tools.ValidateCommonOptions(&commonRawOpts)
		if err != nil {
			return nil, fmt.Errorf("csdfcoverselectcmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		if commonOpts.Version {
			return &Options{Common: tools.CommonOptionsVersion}, nil
		}
		if *budget < 0 {
			return nil, fmt.Errorf("csdfcoverselectcmd.NewParseOptionsFunc: -budget %d is negative", *budget)
		}

		limit := *budget
		if limit == 0 {
			limit = math.MaxInt
		}

		_, bs, err := tools.ValidateArgsAsFileInput(flags.Args(), inout)
		if err != nil {
			return nil, fmt.Errorf("csdfcoverselectcmd.NewParseOptionsFunc: %w", err)
		}
		rows, err := cover.ReadRows(bytes.NewReader(bs))
		if err != nil {
			return nil, fmt.Errorf("csdfcoverselectcmd.NewParseOptionsFunc: %w", err)
		}

		opts := &Options{Common: commonOpts, Rows: rows, Weights: cover.Weights{}, Limit: limit, JSON: *asJSON}
		if *universe != "" {
			bs, err := readFlagFile(*universe)
			if err != nil {
				return nil, fmt.Errorf("csdfcoverselectcmd.NewParseOptionsFunc: -universe %s: %w", *universe, err)
			}
			if opts.Universe, err = cover.ReadKeys(bytes.NewReader(bs)); err != nil {
				return nil, fmt.Errorf("csdfcoverselectcmd.NewParseOptionsFunc: -universe %s: %w", *universe, err)
			}
		}
		if *weights != "" {
			bs, err := readFlagFile(*weights)
			if err != nil {
				return nil, fmt.Errorf("csdfcoverselectcmd.NewParseOptionsFunc: -weights %s: %w", *weights, err)
			}
			if opts.Weights, err = cover.ReadWeights(bytes.NewReader(bs)); err != nil {
				return nil, fmt.Errorf("csdfcoverselectcmd.NewParseOptionsFunc: -weights %s: %w", *weights, err)
			}
		}
		return opts, nil
	}
}

// readFlagFile reads the file a flag names; standard input is the rows'.
func readFlagFile(path string) ([]byte, error) {
	inputs, err := tools.ReadFileInputs([]string{path})
	if err != nil {
		return nil, err
	}
	return inputs[0].Bytes, nil
}
