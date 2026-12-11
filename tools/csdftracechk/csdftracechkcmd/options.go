package csdftracechkcmd

import (
	"errors"
	"flag"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolglue"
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
			fmt.Fprintf(w, `Usage: csdftracechk [options] <diagram.puml|diagram.png|-> [trace.json ...]

Checks whether each trace is a trace of the Composable State Diagram, and
writes a Markdown report to standard output. A trace is a trace JSON, one
per file: {"version": 3, "steps": [...]}, each step {"event": E} of a
visible event E in order, and {"end": true}, ✓, last if the trace ends. A
step may carry "guard", the values of the guards of the steps of a run up
to it, which is read and not used. An unknown field is refused, and so is
a trace TSV of an earlier release, which csdftraceconv writes as a trace
JSON. The internal event "tau" cannot appear. A trace may state
"refusals" too, as csdffailurechk reads them, but one that states a
refusal is refused: refusals make failures, which are csdffailurechk's to
check.

An end edge q --> [*] is an edge from q on termination, written ✓ in a
trace, after which nothing happens: q, which has no other edge out,
refuses every visible event and accepts ✓, and every other stable state
refuses ✓. ✓ may only be the last event of a trace, and [*] is no event.
A trace ending in ✓ is one of the diagram when some run takes an end edge
last; the report writes that step as the end edge drawn and names no state
after it.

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

-require no-internal-refusal requires that the diagram perform the trace
a_1 ... a_n and never refuse its next event by internal choice, after every
prefix s_i:

  π ∈ traces(diagram) ∧ ∀ i < n. (s_i, {a_(i+1)}) ∉ failures(diagram)

which is what an environment offering the events one at a time needs to
have each accepted. The report lists the runs and their obligation as above,
then, for every event and every path performing the prefix before it, the
obligation

  ∀ v@0 k#1 v@1 ... . start(v@0) ∧ step_1(v@0, k#1, v@1) ∧ ... → unstable(v@i) ∨ enabled(v@i)

that the state reached is unstable (some tau edge is enabled) or can
perform the event (some edge for it has its guard true and its post
satisfiable); FAILS settles that the requirement fails, HOLDS settles it
only for the listed paths. A path to a stable state with no edge for the
next event has the obligation that the path is infeasible: with
A --> B : 1, A --> C : 1 and C --> D : 2, after 1 the diagram may be in B,
which refuses 2 by internal choice. When no clause lies along such a path
the requirement fails whatever the clauses: the report says REQUIREMENT
FAILS and the exit status is 1. Otherwise it says REFUSAL POSSIBLE when
every guard is true, and the exit status stays 0. A nondeterministic
diagram thus has traces this fails. For a diagram that does not diverge,
the requirement, in obligation and verdict, is csdftracechk on the trace
together with csdffailurechk -expect absent on each failure
(s_i, {a_(i+1)}) given in a file of its own. It cannot be combined with
-expect absent. Divergence is csdflivelockfree's business.

`+tracechkcli.EventsUsage+``+toolglue.LiftUsage+`
Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdftracechk examples/csdfparallel/vending_machine.puml trace.json
  $ csdftracechk examples/csdfparallel/vending_machine.puml trace1.json trace2.json
  $ csdftracechk -expect absent examples/csdfparallel/vending_machine.puml outside.json
  $ csdftracechk -require no-internal-refusal examples/csdfparallel/vending_machine.puml trace.json
  $ csdfparallel -sync 'insert?coin' a.puml b.puml | csdftracechk - trace.json
  $ (echo path; find traces -name '*.json') | csdftracechk -traces - examples/csdfparallel/vending_machine.puml

See examples/csdftracechk/ for a specification, implementations of it, the
checks run on them and what they print.
`)
		}

		var require string
		flags.StringVar(&require, "require", "", "a requirement checked of the diagram along each trace: no-internal-refusal (default: none)")

		raw := tracechkcli.Declare(flags)
		return tracechkcli.Parse(flags, raw, args, inout, func(e tracechk.Expect) (tracechk.Mode, error) {
			return modeOf(require, e)
		})
	}
}

// modeOf is the mode of a -require spelling and the expectation e.
func modeOf(require string, e tracechk.Expect) (tracechk.Mode, error) {
	r, err := tracechk.ParseRequirement(require)
	if err != nil {
		return tracechk.Mode{}, err
	}
	m, err := tracechk.NewMode(r, e)
	if errors.Is(err, tracechk.ErrAbsentUnderMust) {
		return tracechk.Mode{}, tracechkcli.OptionError("-expect absent cannot be combined with -require "+require, err)
	}
	return m, err
}
