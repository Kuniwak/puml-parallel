package csdffailurechkcmd

import (
	"flag"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolglue"
	"github.com/Kuniwak/puml-parallel/v14/tools/tracechkcli"
)

// Options are the parsed options of csdffailurechk.
type Options = tracechkcli.Options

func NewParseOptionsFunc() cli.ParseOptionsFunc[*Options] {
	return func(args []string, inout *cli.ProcInout) (*Options, error) {
		flags := flag.NewFlagSet("csdffailurechk", flag.ContinueOnError)
		flags.SetOutput(inout.Stderr)
		flags.Usage = func() {
			w := flags.Output()
			fmt.Fprintf(w, `Usage: csdffailurechk [options] <diagram.puml|diagram.png|-> [failures.json ...]

Checks whether stable failures are failures of the Composable State Diagram,
and writes a Markdown report to standard output. A trace JSON, as
csdftracechk reads it, states a trace and failures sharing its prefixes in
its "refusals": each {"after": K, "events": [...]}, the events the diagram
refuses after the first K events of the trace, K from 0 to their number.
Each refusal states one failure (s_K, X), s_K the first K events and X its
events, and each is checked on its own: the diagram may make each along a
run of its own, which is not the refusal-testing reading in which one run
makes them all. A trace with no refusal is refused, since a failure needs
one: a trace alone is csdftracechk's to check. The internal event "tau"
cannot appear in either.

An end edge q --> [*] is an edge from q on termination, written ✓ in a
trace, after which nothing happens: q, which has no other edge out,
refuses every visible event and accepts ✓, and every other stable state
refuses ✓. ✓ may only be the last event of a trace, and [*] is no event.
A refusal may hold ✓.

The check takes every guard as true, following tau edges silently and
keeping every state a nondeterministic diagram may be in. The trace is
checked as csdftracechk checks it: it is rejected, with exit status 1, when
no run performs it, and otherwise the report lists every run performing it
and the obligation that the clauses along some run can all hold. A refusal
is checked at the states the diagram may be in after its prefix (tau steps
after the last event included). A state refuses its events iff every
blocker out of it is disabled: every tau edge, which would make it
unstable, and every edge for one of its events. The report lists every path
to a state with no blocker that has neither a guard nor a post, the
blockers out of the state reached, and the obligation

  (∃ v@0 ... . clauses along the path ∧ ¬enabled(b_1) ∧ ¬enabled(b_2) ∧ ...) ∨ ...

over the clauses (docs/SYNTAX.md), with a disjunct per path, that along
some path the clauses can all hold with every blocker disabled; v@i is the
variable v after step i and k#i the field k step i receives. HOLDS settles
that the diagram has the failure; FAILS settles it only for the listed
paths, since a path never revisits a state within one run of tau edges.
The refusal is shown with every guard true when some listed state has no
blocker at all; otherwise it is reported as REFUSAL NOT SHOWN, with the
same obligation, and the exit status stays 0. Only when every state the
diagram may be in has a blocker with neither a guard nor a post, which is
taken as enabled, is the refusal reported as rejected, with exit status 1:
a false guard only removes states, so the diagram cannot make it whatever
its clauses. The report ends with a prompt asking a reader (a person or an
LLM) to decide the obligations; the atoms are not evaluated, so this tool
never decides that itself.

What the failures of each TSV are expected to be is chosen by -expect:

  present  failures of the diagram, the trace a trace of it (default)
  absent   not all of them: the trace is no trace of the diagram, or some
           failure is no failure of it

Under absent, a TSV rejected as above is reported as ABSENT. One whose
obligations simplify to true, as when no clause lies along some run and
some path to each refusal, is present whatever the clauses; it is reported
as PRESENT, and the exit status is 1. Any other is reported as PRESENT when
every guard is true, or as REFUSAL NOT SHOWN, with the condition under
which it is absent after all, "Absent iff": the obligation of its runs or
of some refusal fails; its prompt asks for ABSENT or PRESENT, and the exit
status stays 0. To expect each failure absent on its own, give each in a
TSV of its own. Under either expectation the exit status is 1 only for a
verdict no clause can change.

`+tracechkcli.EventsUsage+toolglue.LiftUsage+`
Options:
`)
			flags.PrintDefaults()
			fmt.Fprintf(w, `
Examples:
  $ csdffailurechk examples/csdfparallel/vending_machine.puml failures.json
  $ csdffailurechk -expect absent impl.puml outside.json
  $ (echo path; find failures -name '*.json') | csdffailurechk -traces - examples/csdfparallel/vending_machine.puml

See examples/csdftracechk/ for a specification, implementations of it, the
checks run on them and what they print.
`)
		}

		raw := tracechkcli.Declare(flags)
		return tracechkcli.Parse(flags, raw, args, inout, func(e tracechk.Expect) (tracechk.Mode, error) {
			return tracechk.NewMode(tracechk.ReadingMay, e)
		})
	}
}
