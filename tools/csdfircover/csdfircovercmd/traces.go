package csdfircovercmd

import (
	"bytes"
	"errors"
	"flag"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/cover"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ircover"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdftracechk/csdftracechkcmd"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

type tracesOptions struct {
	Common  *tools.CommonOptions
	Match   csdftracechkcmd.MatchName
	Diagram *core.Diagram
	Traces  []tracechk.Trace
}

// CommonOptions returns the parsed common options.
func (o *tracesOptions) CommonOptions() *tools.CommonOptions { return o.Common }

func parseTraces() cli.ParseOptionsFunc[*tracesOptions] {
	return func(args []string, inout *cli.ProcInout) (*tracesOptions, error) {
		flags := flag.NewFlagSet("csdfircover traces", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: csdfircover traces [options] <diagram.json|-> <trace.tsv> [trace.tsv ...]

Prints the coverage items each trace covers, of a diagram as csdfpromote
-format json prints it, as CSDF-COVER JSON Lines of {"candidate",
"criterion", "item"}, the candidate being the trace's path: csdfcoverselect's
input. The items are those csdfircover universe prints.

A trace is a TSV as csdftracechk reads it, and its events are looked up in
the diagram by -match as csdftracechk looks them up. A run of the trace is a
path from the start state performing its events, the tau edges before each
event included and none after the last; it covers the end edges of the
state it ends in. Every guard is taken as true and no
clause is evaluated, so a run may be one the clauses rule out.

The diagram may be nondeterministic, so a trace can have several runs. An
item counts for a trace only if every run of the trace covers it; an item
only some runs cover is warned of on standard error, and so is a trace with
no run.

Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdfircover traces d.json t/*.tsv | csdfcoverselect -universe universe.jsonl
`)
		}
		var match string
		flags.StringVar(&match, "match", string(csdftracechkcmd.MatchNameExact), "how a trace event is looked up in the diagram, as csdftracechk's -match: exact|prefix")
		var commonRawOpts tools.CommonRawOptions
		tools.DeclareCommonOptions(flags, &commonRawOpts)
		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return &tracesOptions{Common: tools.CommonOptionsHelp}, nil
			}
			return nil, fmt.Errorf("csdfircovercmd.parseTraces: parse failed: %w", err)
		}
		commonOpts, err := tools.ValidateCommonOptions(&commonRawOpts)
		if err != nil {
			return nil, fmt.Errorf("csdfircovercmd.parseTraces: validate common options failed: %w", err)
		}
		if commonOpts.Version {
			return &tracesOptions{Common: tools.CommonOptionsVersion}, nil
		}
		m, err := csdftracechkcmd.ParseMatchName(match)
		if err != nil {
			return nil, fmt.Errorf("csdfircovercmd.parseTraces: %w", err)
		}

		rest := flags.Args()
		if len(rest) < 2 {
			return nil, errors.New("csdfircovercmd.parseTraces: want a diagram and at least one trace TSV")
		}
		bs, err := tools.ValidateArgsAsFilePath(rest[:1], inout)
		if err != nil {
			return nil, fmt.Errorf("csdfircovercmd.parseTraces: %w", err)
		}
		d, err := readDiagram(bs)
		if err != nil {
			return nil, fmt.Errorf("csdfircovercmd.parseTraces: %w", err)
		}
		// Traces never come from standard input: two could not be told apart
		// in one stream.
		inputs, err := tools.ReadFileInputs(rest[1:])
		if err != nil {
			return nil, fmt.Errorf("csdfircovercmd.parseTraces: %w", err)
		}
		traces := make([]tracechk.Trace, 0, len(inputs))
		for _, input := range inputs {
			trace, err := tracechk.ReadTrace(input.Name, bytes.NewReader(input.Bytes))
			if err != nil {
				return nil, fmt.Errorf("csdfircovercmd.parseTraces: %w", err)
			}
			traces = append(traces, trace)
		}
		return &tracesOptions{Common: commonOpts, Match: m, Diagram: d, Traces: traces}, nil
	}
}

func mainTraces() cli.MainFunc[*tracesOptions] {
	return func(opts *tracesOptions, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}
		for _, trace := range opts.Traces {
			runs := tracechk.Runs(opts.Match.Rule(), opts.Diagram, trace.Events)
			if len(runs) == 0 {
				fmt.Fprintf(inout.Stderr, "warning: %s: no run of the diagram performs the trace\n", trace.Name)
				continue
			}
			all, some := ircover.Judge(opts.Diagram, runs)
			for _, k := range some {
				fmt.Fprintf(inout.Stderr, "warning: %s: some runs of the trace cover %s %q, not every one\n", trace.Name, k.Criterion, k.Item)
			}
			rows := make([]cover.Row, 0, len(all))
			for _, k := range all {
				rows = append(rows, cover.Row{Candidate: trace.Name, Criterion: k.Criterion, Item: k.Item})
			}
			if err := cover.WriteRows(inout.Stdout, rows); err != nil {
				return fmt.Errorf("csdfircovercmd.mainTraces: %w", err)
			}
		}
		return nil
	}
}
