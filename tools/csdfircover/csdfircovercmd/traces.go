package csdfircovercmd

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/cover"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ircover"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

type tracesOptions struct {
	Common  *tools.CommonOptions
	Match   tracechk.MatchName
	Diagram *core.Diagram
	// Traces are the trace TSVs as read; they are parsed by the main function.
	Traces []tools.FileInput
}

// CommonOptions returns the parsed common options.
func (o *tracesOptions) CommonOptions() *tools.CommonOptions { return o.Common }

func parseTraces() cli.ParseOptionsFunc[*tracesOptions] {
	return func(args []string, inout *cli.ProcInout) (*tracesOptions, error) {
		flags := flag.NewFlagSet("csdfircover traces", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: csdfircover traces [options] <diagram.json|-> [trace.tsv ...]

Prints the coverage items each trace covers, of a diagram as csdfpromote
-format json prints it, as CSDF-COVER JSON Lines of {"candidate",
"criterion", "item"}, the candidate being the trace's path: csdfcoverselect's
input. The items are those csdfircover universe prints, identical edges
one item there as here.

A trace is a TSV as csdffailurechk reads it, its refuse column optional,
and its events are looked up in the diagram by -match as csdftracechk and
csdffailurechk look them up. A run of the trace is a
path from the start state performing its events, the tau edges before each
event included and none after the last; it covers the end edges of the
state it ends in. A refusal of the trace (its refuse column) covers
"S refuses e" when e is one of its events and S, a stable state the
diagram may be in after its prefix (tau edges after the last event
followed), has no edge for any of them; every run makes it there when S is
the only stable state there. A refusal no stable state there makes, as
when no state there is stable, the diagram diverging, covers nothing and is
warned of on standard error. Every guard is taken as true, stability
included: a state with a tau edge is unstable whatever its guard. No clause
is evaluated, so a run may be one the clauses rule out.

The diagram may be nondeterministic, so a trace can have several runs. An
item counts for a trace only if every run of the trace covers it; an item
only some runs cover, a refusal item included, is warned of on standard
error, and so is a trace with no run. Neither fails the run: the exit status is 0, unlike csdftracechk's and csdffailurechk's,
for the output feeds a selector and one odd trace should not stop the
pipeline.

The guard items csdfircover universe lists with a glue are not judged
yet: no trace covers one here.

The diagram may be "-" for standard input; traces must be files. Too many
traces for the command line can be listed in a TSV given by -traces, as
csdftracechk reads it: the header "path", then a path per row; it is added
to the trace arguments, and may be "-" for standard input unless the
diagram is.

Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdfircover traces d.json t/*.tsv | csdfcoverselect -universe universe.jsonl
`)
		}
		var match string
		flags.StringVar(&match, "match", string(tracechk.MatchNameExact), "how a trace event is looked up in the diagram, as csdftracechk's -match: exact|prefix")
		var traceList string
		tools.DeclareTraceListOption(flags, &traceList)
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
		m, err := tracechk.ParseMatchName(match)
		if err != nil {
			return nil, fmt.Errorf("csdfircovercmd.parseTraces: %w", err)
		}

		rest := flags.Args()
		if len(rest) < 1 {
			return nil, errors.New("csdfircovercmd.parseTraces: want a diagram")
		}
		bs, err := tools.ValidateArgsAsFilePath(rest[:1], inout)
		if err != nil {
			return nil, fmt.Errorf("csdfircovercmd.parseTraces: validate arguments failed: %w", err)
		}
		d, err := readDiagram(bs)
		if err != nil {
			return nil, fmt.Errorf("csdfircovercmd.parseTraces: read the diagram failed: %w", err)
		}
		inputs, err := tools.ReadTraceInputs(rest[0], rest[1:], traceList, inout)
		if err != nil {
			return nil, fmt.Errorf("csdfircovercmd.parseTraces: %w", err)
		}
		return &tracesOptions{Common: commonOpts, Match: m, Diagram: d, Traces: inputs}, nil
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
		items := ircover.New(opts.Diagram)
		for _, input := range opts.Traces {
			trace, err := tracechk.ReadTrace(input.Name, bytes.NewReader(input.Bytes))
			if err != nil {
				return fmt.Errorf("csdfircovercmd.mainTraces: %w", err)
			}
			j := items.JudgeTrace(opts.Match.Rule(), trace)
			if j.NoRun {
				fmt.Fprintf(inout.Stderr, "warning: %s: no run of the diagram performs the trace\n", trace.Name)
				continue
			}
			for _, r := range j.Unmade {
				fmt.Fprintf(inout.Stderr, "warning: %s: with every guard true, no stable state the diagram may be in after %d events refuses %s, so the refusal covers nothing\n", trace.Name, r.After, "`"+strings.Join(r.Events, "` `")+"`")
			}
			for _, k := range j.Partial {
				fmt.Fprintf(inout.Stderr, "warning: %s: some runs of the trace cover %s %q, not every one\n", trace.Name, k.Criterion, k.Item)
			}
			if err := cover.WriteRows(inout.Stdout, j.Rows); err != nil {
				return fmt.Errorf("csdfircovercmd.mainTraces: %w", err)
			}
		}
		return nil
	}
}
