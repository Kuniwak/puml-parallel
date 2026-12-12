package csdfircovercmd

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/cover"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/cliflag"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/driver/guardjudge"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ircover"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolinput"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

type tracesOptions struct {
	Common  *tools.CommonOptions
	Diagram *core.Diagram
	// Traces are the trace JSONs as read; they are parsed by the main function.
	Traces []toolinput.FileInput
	// Model is the command line of the built model judging the guard
	// items, "" of none; MaxRuns bounds the runs of each prefix of a trace it replays.
	Model   string
	MaxRuns int
}

// CommonOptions returns the parsed common options.
func (o *tracesOptions) CommonOptions() *tools.CommonOptions { return o.Common }

func parseTraces() cli.ParseOptionsFunc[*tracesOptions] {
	return func(args []string, inout *cli.ProcInout) (*tracesOptions, error) {
		flags := flag.NewFlagSet("csdfircover traces", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: csdfircover traces [options] <diagram.json|-> [trace.json ...]

Prints the coverage items each trace covers, of a diagram as csdfpromote
-format json prints it, as CSDF-COVER JSON Lines of {"candidate",
"criterion", "item"}, the candidate being the trace's path: csdfcoverselect's
input. The items are those csdfircover universe prints.

A trace is a trace JSON as csdffailurechk reads it, its "refusals" optional,
and its events are looked up in the diagram as csdftracechk and
csdffailurechk look them up. A run of the trace is a
path from the start state performing its events, the tau edges before each
event included and none after the last; it covers an end edge only by
taking it, as its last event, ✓. A refusal of the trace (of its "refusals") covers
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

With -model, the command line of a built model of the diagram (an
emitted model's executable, docs/COMPILED_MODEL.md, Drivers), the guard
items csdfircover universe lists with a glue are judged too: the model
replays each trace (its guard judge, --guard-traces) and gives the value
of each leaf of the guard of each edge out of each state a run reaches.
An event's field is read as a literal of the model's glue: put?1 is the
integer 1 and put?"1" the string "1", a name such as put?n any value. A
run is one of the model, its clauses evaluated: the tau steps before
each event, and also the runs going on by tau steps after the last
event. A leaf true is covered only by the edge a run takes; a leaf false
also by an edge out of a state the run reaches, taken or not. An item
every run covers counts for the trace; one some runs cover, among them
an item only a run going on past the last event covers, is warned of on
standard error. -max-runs bounds the runs of every prefix of a trace:
more runs performing its first k events, for any k, or more runs of the
whole trace with those going on past its end, end the command with exit
status 2, saying so: no trace is judged in part. The model refuses a
bound not positive. Without -model no trace covers a guard item.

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
  $ csdfircover traces d.json t/*.json | csdfcoverselect -universe universe.jsonl
  $ ./model/check --witness w | csdfircover traces -model ./model/check d.json -traces - \
      | csdfcoverselect -universe universe.jsonl
`)
		}
		var traceList string
		toolinput.DeclareTraceListOption(flags, &traceList)
		var model string
		flags.StringVar(&model, "model", "", "judge the guard items by the built `model` of the diagram, a command line")
		var maxRuns int
		flags.IntVar(&maxRuns, "max-runs", cliflag.DefaultMaxRuns, "with -model, refuse a trace any prefix of which more than this many runs of the model perform, the whole trace with the runs going on past its end")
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

		maxRunsGiven := false
		flags.Visit(func(f *flag.Flag) { maxRunsGiven = maxRunsGiven || f.Name == "max-runs" })
		if maxRunsGiven && model == "" {
			return nil, fmt.Errorf("csdfircovercmd.parseTraces: %w", errNoModel)
		}
		rest := flags.Args()
		if len(rest) < 1 {
			return nil, errors.New("csdfircovercmd.parseTraces: want a diagram")
		}
		bs, err := toolinput.ValidateArgsAsFilePath(rest[:1], inout)
		if err != nil {
			return nil, fmt.Errorf("csdfircovercmd.parseTraces: validate arguments failed: %w", err)
		}
		d, err := readDiagram(bs)
		if err != nil {
			return nil, fmt.Errorf("csdfircovercmd.parseTraces: read the diagram failed: %w", err)
		}
		inputs, err := toolinput.ReadTraceInputs(rest[0], rest[1:], traceList, inout)
		if err != nil {
			return nil, fmt.Errorf("csdfircovercmd.parseTraces: %w", err)
		}
		return &tracesOptions{Common: commonOpts, Diagram: d, Traces: inputs, Model: model, MaxRuns: maxRuns}, nil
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
		var guards map[string]guardjudge.Judged
		if opts.Model != "" {
			names := make([]string, len(opts.Traces))
			for i, input := range opts.Traces {
				names[i] = input.Name
			}
			var err error
			if guards, err = judgeGuards(opts.Model, opts.MaxRuns, names, inout); err != nil {
				return err
			}
		}
		for _, input := range opts.Traces {
			trace, err := tracechk.ReadTrace(input.Name, bytes.NewReader(input.Bytes))
			if err != nil {
				return fmt.Errorf("csdfircovercmd.mainTraces: %w", err)
			}
			j, err := items.JudgeTrace(trace)
			if err != nil {
				return fmt.Errorf("csdfircovercmd.mainTraces: %w", err)
			}
			if j.NoRun {
				fmt.Fprintf(inout.Stderr, "warning: %s: no run of the diagram performs the trace\n", trace.Name)
				continue
			}
			if g, ok := guards[trace.Name]; ok {
				if g.Runs == 0 {
					fmt.Fprintf(inout.Stderr, "warning: %s: no run of the model performs the trace, its clauses evaluated, so it covers no guard item\n", trace.Name)
				}
				rows, partial := items.GuardRows(trace.Name, g.All, g.Some)
				j.Rows, j.Partial = append(j.Rows, rows...), append(j.Partial, partial...)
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
