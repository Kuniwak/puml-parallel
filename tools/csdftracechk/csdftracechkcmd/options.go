package csdftracechkcmd

import (
	"flag"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/tracechkcli"
)

// Options are the parsed options of csdftracechk.
type Options = tracechkcli.Options

func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet("csdftracechk", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: csdftracechk [options] <diagram.puml|diagram.png|-> [trace.tsv ...]

Checks whether each trace is a trace of the Composable State Diagram, and
writes a Markdown report to standard output. A trace is a TSV whose header
is the column "event"; every other row is one visible event. The TSV is read
as CSV with a tab delimiter, so a field may be quoted to hold a tab or a
newline, and blank lines are skipped. The internal event "tau" cannot
appear. A TSV may have a column "refuse" too, as csdffailurechk reads it,
but a TSV that states a refusal in it is refused: refusals make failures,
which are csdffailurechk's to check.

The check takes every guard as true, following tau edges silently and
keeping every state a nondeterministic diagram may be in. A trace is
rejected, with exit status 1, when no state the diagram may be in after a
prefix has an edge for the next event: no run performs it, and since a
false guard only removes runs, it is no trace of the diagram whatever its
clauses. Otherwise the report lists every run performing the trace (tau
steps before each event included) and the obligation

  (∃ v@0 k#1 v@1 ... . start(v@0) ∧ step_1(v@0, k#1, v@1) ∧ ...) ∨ ...

over the clauses (docs/SYNTAX.md), with a disjunct per run, where v@i is the
variable v after step i and k#i the field k step i receives: the clauses
along some run can all hold. It ends with a prompt asking a reader (a
person or an LLM) to decide it. The atoms are not evaluated, so this tool
never decides that itself; HOLDS settles that the trace is one of the
diagram, and FAILS settles it only for the listed runs, since a path never
revisits a state within one run of tau edges and runs going round a tau
cycle are not listed. The exit status is then 0.

What each trace is expected to be is chosen by -expect:

  present  a trace of the diagram (default)
  absent   no trace of the diagram

Under absent, a trace rejected as above is reported as ABSENT. A trace whose
obligation simplifies to true, as when no clause lies along some run, is a
trace whatever the clauses; it is reported as PRESENT, and the exit status
is 1. Any other trace is reported as PRESENT when every guard is true, with
the condition under which it is absent after all, "Absent iff", and a prompt
asking for ABSENT or PRESENT; the exit status stays 0. Under either
expectation the exit status is 1 only for a verdict no clause can change.

-assume no-internal-refusal checks the trace under an assumption on the
diagram instead: for every prefix s_i of the trace a_1 ... a_n, the diagram
never refuses the next event by internal choice,

  ∀ i < n. (s_i, {a_(i+1)}) ∉ failures(diagram)

which is what an environment offering the events one at a time needs to
have each accepted. A trace is then rejected, with exit status 1, when some
stable state reachable after a prefix has no edge for the next event, so
with A --> B : 1, A --> C : 1 and C --> D : 2 the trace 1, 2 is rejected:
after 1 the diagram may be in B, which refuses 2. A nondeterministic diagram
thus has traces this rejects. The report says which prefix, which states,
and along which paths the refusing state is reached, with the condition
under which the refusal is not real (every such path is infeasible).
Otherwise the report lists, for every event and every path performing the
prefix before it, the obligation

  ∀ v@0 k#1 v@1 ... . start(v@0) ∧ step_1(v@0, k#1, v@1) ∧ ... → unstable(v@i) ∨ enabled(v@i)

that the state reached is unstable (some tau edge is enabled) or can
perform the event (some edge for it has its guard true and its post
satisfiable); FAILS settles that the assumption fails, HOLDS settles it
only for the listed paths. For a diagram that does not diverge, the
assumption is what csdffailurechk -expect absent checks of each failure
(s_i, {a_(i+1)}) given in a file of its own. It cannot be combined with
-expect absent. Divergence is csdflivelockfree's business.

`+tracechkcli.EventsUsage+``+tools.LiftUsage+`
Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdftracechk examples/csdfparallel/vending_machine.puml trace.tsv
  $ csdftracechk -match prefix examples/csdfparallel/vending_machine.puml trace1.tsv trace2.tsv
  $ csdftracechk -expect absent examples/csdfparallel/vending_machine.puml outside.tsv
  $ csdftracechk -assume no-internal-refusal examples/csdfparallel/vending_machine.puml trace.tsv
  $ csdfparallel -sync 'insert?coin' a.puml b.puml | csdftracechk - trace.tsv
  $ (echo path; find traces -name '*.tsv') | csdftracechk -traces - examples/csdfparallel/vending_machine.puml
`)
		}

		var assume string
		flags.StringVar(&assume, "assume", "", "an assumption the check makes of the diagram: no-internal-refusal (default: none)")

		raw := tracechkcli.Declare(flags)
		return tracechkcli.Parse(flags, raw, args, inout, func(e tracechk.Expect) (tracechk.Mode, error) {
			return modeOf(assume, e)
		})
	}
}

// noInternalRefusal is the -assume spelling of the must reading: the diagram
// never refuses the next event of a trace by internal choice.
const noInternalRefusal = "no-internal-refusal"

// modeOf is the mode of an -assume spelling and the expectation e.
func modeOf(assume string, e tracechk.Expect) (tracechk.Mode, error) {
	var r tracechk.Reading
	switch assume {
	case "":
		r = tracechk.ReadingMay
	case noInternalRefusal:
		r = tracechk.ReadingMust
	default:
		return tracechk.Mode{}, fmt.Errorf("unknown assumption %q (want %s)", assume, noInternalRefusal)
	}
	m, err := tracechk.NewMode(r, e)
	if err != nil {
		// NewMode refuses only absence under the must reading; the message
		// names the options rather than the reading.
		return tracechk.Mode{}, fmt.Errorf("-expect absent cannot be combined with -assume %s, which reads a trace as accepted at every step and is no membership whose absence could be stated", noInternalRefusal)
	}
	return m, nil
}
