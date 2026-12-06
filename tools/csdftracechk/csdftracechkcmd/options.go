package csdftracechkcmd

import (
	"errors"
	"flag"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

type Options struct {
	Common *tools.CommonOptions
	// Glue names the glue lifting the markers of a language other than go.
	Glue    csdfbmc.GlueCommand
	Match   tracechk.MatchName
	Mode    tracechk.Mode
	Diagram []byte
	// Traces are the trace TSVs as read; they are parsed by the main function.
	Traces []tools.FileInput
}

// CommonOptions returns the parsed common options.
func (o *Options) CommonOptions() *tools.CommonOptions { return o.Common }

func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet("csdftracechk", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: csdftracechk [options] <diagram.puml|diagram.png|-> [trace.tsv ...]

Checks whether each trace is a trace of the Composable State Diagram in the
stable-failures sense, and writes a Markdown report to standard output. A trace
is a TSV whose header is the column "event" and, optionally and in either
order, the column "refuse"; every other row is one visible event, then the
events, separated by single spaces, the diagram refuses after the trace up to
and including that event. A row whose event is empty states a refusal without
a new event, so its refuse may not be empty; that is how a refusal before the
first event is written. A refused event is written without spaces, so an
event whose value holds a space cannot be listed in refuse. The TSV is read as CSV with a tab delimiter, so a field
may be quoted to hold a tab or a newline, and blank lines are skipped. The
internal event "tau" cannot appear in either column.

What being a trace of the diagram means is chosen by -reading:

  must  after every prefix, no stable state the diagram may have reached by
        performing it refuses the next event, so an environment offering the
        events one at a time is guaranteed to have each accepted, and a
        nondeterministic branch that gets stuck rejects the trace (default)
  may   some run performs the whole trace, tau steps followed silently:
        membership in the traces of the diagram, so the other branch may
        carry the trace

The check first takes every guard as true. Under must, if some stable state
reachable after a prefix has no edge for the next event, the report says
which prefix, which states, and along which paths that state is reached,
together with the condition under which the refusal is not real after all
(every such path is infeasible), and the exit status is 1. Otherwise the report lists, for every
event and every path performing the prefix before it (tau steps included), the
guards and posts along the path and the obligation

  ∀ v@0 k#1 v@1 ... . start(v@0) ∧ step_1(v@0, k#1, v@1) ∧ ... → unstable(v@i) ∨ enabled(v@i)

over the clauses (docs/SYNTAX.md), where v@i is the variable v after step i and
k#i the field k step i receives, that the state reached is unstable (some tau edge is enabled) or can perform
the event (some edge for it has its guard true and its post satisfiable),
followed by a prompt asking a reader (a person or an LLM) to decide them. The
atoms are not evaluated, so this tool never decides that itself; the
exit status is 0 when every trace passed the all-guards-true check. A path
never revisits a state within one run of tau edges, so a tau cycle yields
finitely many paths and the ones going round it are not listed; divergence is
csdflivelockfree's business.

Under may, a trace is rejected, with exit status 1, only when no state the
diagram may be in after a prefix has an edge for the next event: no run
performs it, and since a false guard only removes runs, it is no trace of
the diagram whatever its clauses. Otherwise the report lists every run
performing the trace (tau steps before each event included) and the
obligation

  (∃ v@0 k#1 v@1 ... . start(v@0) ∧ step_1(v@0, k#1, v@1) ∧ ...) ∨ ...

with a disjunct per run, that the clauses along some run can all hold.
HOLDS settles that the trace is one of the diagram; FAILS settles it only
for the listed runs.

A refusal is checked at the states the diagram may be in after its prefix
(tau steps after the last event included). A state refuses its events iff
every blocker out of it is disabled: every tau edge, which would make it
unstable, and every edge for one of its events. A refusal of an accepted
trace is listed with every path to a state with no blocker that has neither
a guard nor a post, the blockers out of the state reached, and the
obligation

  (∃ v@0 ... . clauses along the path ∧ ¬enabled(b_1) ∧ ¬enabled(b_2) ∧ ...) ∨ ...

with a disjunct per path, that along some path the clauses can all hold
with every blocker disabled. HOLDS settles that the diagram makes the
refusal; FAILS settles it only for the listed paths. The refusal is shown
with every guard true when some listed state has no blocker at all;
otherwise it is reported as REFUSAL NOT SHOWN, with the same obligation, and
the exit status stays 0. Only when every state the diagram may be in has a
blocker with neither a guard nor a post, which is taken as enabled, is the
refusal reported as rejected, with exit status 1: a false guard only removes
states, so the diagram cannot make it whatever its clauses. A refusal whose
obligation holds makes the prefix and the refused events a stable failure of
the diagram; several refusals are several such failures, each of its own
prefix.

What each trace with its refusals is expected to be is chosen by -expect:

  present one of the diagram (default)
  absent  not one of the diagram: the trace is no trace of it, or some
          refusal is no failure of its prefix; this needs -reading may,
          under which both are memberships

Under absent, a trace rejected, or stating a refusal the diagram cannot
make whatever its guards, is reported as ABSENT. A trace whose obligations
simplify to true, as when no clause lies along some run and some path to
each refusal, holds whatever the clauses; it is reported as PRESENT, and
the exit status is 1.
Any other accepted trace is reported as PRESENT when every guard is true,
or as REFUSAL NOT SHOWN, with the condition under which it is absent after
all, "Absent iff": the obligation of its runs or of some refusal fails;
its prompt asks for ABSENT or PRESENT, and the exit status stays 0. So, as
with present under may, the exit status is 1 only for a verdict no clause
can change.

Events are free-form text and their notation is not fixed, so the way a trace
event is looked up in the diagram is one of two simple rules chosen by -match:

  exact   the event's channel, and a field of each direction in order, each
          ?x or !x with x the field's name or its value, which is not read:
          "insert?coin" and "insert?3" are the event of insert?coin (default)
  prefix  the channel and the first fields, stopping at their boundaries, so
          a trace whose fields were stripped ("insert") matches insert?coin

A value in a trace event may not hold ? or !, which mark its fields, and a
marker needs a value after it: "insert?" matches nothing.

Anything richer is best done to the trace beforehand, e.g. with sed or qhs. The
diagram may be "-" for standard input; traces must be files. Too many traces
for the command line can be listed in a TSV given by -traces, whose header is
the single column "path" and whose every other row is the path of a trace TSV
(relative to the working directory); it is read as a trace TSV is, is added to
the trace arguments, and may be "-" for standard input unless the diagram is.

`+tools.LiftUsage+`
Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdftracechk examples/csdfparallel/vending_machine.puml trace.tsv
  $ csdftracechk -match prefix examples/csdfparallel/vending_machine.puml trace1.tsv trace2.tsv
  $ csdftracechk -reading may examples/csdfparallel/vending_machine.puml trace.tsv
  $ csdftracechk -reading may -expect absent examples/csdfparallel/vending_machine.puml outside.tsv
  $ csdfparallel -sync 'insert?coin' a.puml b.puml | csdftracechk - trace.tsv
  $ (echo path; find traces -name '*.tsv') | csdftracechk -traces - examples/csdfparallel/vending_machine.puml
`)
		}

		var match string
		flags.StringVar(&match, "match", string(tracechk.MatchNameExact), "how a trace event is looked up in the diagram: exact|prefix")

		var reading string
		flags.StringVar(&reading, "reading", "must", "what a trace being one of the diagram means: must|may")

		var expect string
		flags.StringVar(&expect, "expect", "present", "what each trace with its refusals is expected to be: present|absent (absent needs -reading may)")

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
			return nil, fmt.Errorf("csdftracechkcmd.NewParseOptionsFunc: parse failed: %w", err)
		}

		commonOpts, err := tools.ValidateCommonOptions(&commonRawOpts)
		if err != nil {
			return nil, fmt.Errorf("csdftracechkcmd.NewParseOptionsFunc: validate common options failed: %w", err)
		}
		if commonOpts.Version {
			return &Options{Common: tools.CommonOptionsVersion}, nil
		}

		m, err := tracechk.ParseMatchName(match)
		if err != nil {
			return nil, fmt.Errorf("csdftracechkcmd.NewParseOptionsFunc: %w", err)
		}

		r, err := tracechk.ParseReading(reading)
		if err != nil {
			return nil, fmt.Errorf("csdftracechkcmd.NewParseOptionsFunc: %w", err)
		}

		e, err := tracechk.ParseExpect(expect)
		if err != nil {
			return nil, fmt.Errorf("csdftracechkcmd.NewParseOptionsFunc: %w", err)
		}
		mode, err := tracechk.NewMode(r, e)
		if err != nil {
			return nil, fmt.Errorf("csdftracechkcmd.NewParseOptionsFunc: %w", err)
		}

		rest := flags.Args()
		if len(rest) < 1 {
			return nil, errors.New("csdftracechkcmd.NewParseOptionsFunc: want a diagram")
		}

		diagram, err := tools.ValidateArgsAsFilePath(rest[:1], inout)
		if err != nil {
			return nil, fmt.Errorf("csdftracechkcmd.NewParseOptionsFunc: validate arguments failed: %w", err)
		}

		traces, err := tools.ReadTraceInputs(rest[0], rest[1:], traceList, inout)
		if err != nil {
			return nil, fmt.Errorf("csdftracechkcmd.NewParseOptionsFunc: %w", err)
		}
		return &Options{Glue: glue, Common: commonOpts, Match: m, Mode: mode, Diagram: diagram, Traces: traces}, nil
	}
}
