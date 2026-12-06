package csdfrefusalscmd

import (
	"bytes"
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/refusals"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracedir"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/tracechkcli"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

// NewMainFunc is the main function of csdfrefusals.
func NewMainFunc() cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}

		d, err := tools.ReadBytesLifted(opts.Glue, inout, opts.Diagram)
		if err != nil {
			return fmt.Errorf("csdfrefusalscmd.NewMainFunc: %w", err)
		}
		m := opts.Match.Rule()
		alphabet := alphabetOf(opts, d)

		// Every trace is read and checked before anything is written, so that
		// a refused one leaves DIR as it was.
		var failures []tracechk.Trace
		for _, input := range opts.Traces {
			fs, err := failuresOf(opts, m, d, alphabet, input, inout.Stderr)
			if err != nil {
				return err
			}
			failures = append(failures, fs...)
		}

		if err := tracedir.Prepare(opts.Out); err != nil {
			return fmt.Errorf("csdfrefusalscmd.NewMainFunc: -o %w", err)
		}
		w := tracedir.NewWriter(opts.Out, inout.Stdout)
		for i, f := range failures {
			if err := w.Write(tracedir.SeqName(i+1), f); err != nil {
				return tools.QuietOnClosedPipe(fmt.Errorf("csdfrefusalscmd.NewMainFunc: %w", err))
			}
		}
		if err := w.Flush(); err != nil {
			return tools.QuietOnClosedPipe(fmt.Errorf("csdfrefusalscmd.NewMainFunc: %w", err))
		}
		return nil
	}
}

// alphabetOf is the alphabet opts says, its entries as written.
func alphabetOf(opts *Options, d *core.Diagram) []string {
	var alphabet []string
	for _, e := range opts.Alphabet.Of(d) {
		alphabet = append(alphabet, e.Text)
	}
	return alphabet
}

// failuresOf are the failures to write of the trace input: the trace with
// each of its maximal refusals, or of its minimal non-refusals under
// -complement, at most opts.Count of them. What leaves none to write is said
// on stderr; a trace stating refusals, or no trace of d with every guard
// true, is refused.
func failuresOf(opts *Options, m tracechk.Match, d *core.Diagram, alphabet []string, input tools.FileInput, stderr io.Writer) ([]tracechk.Trace, error) {
	t, err := tracechk.ReadTrace(input.Name, bytes.NewReader(input.Bytes))
	if err != nil {
		return nil, fmt.Errorf("csdfrefusalscmd.NewMainFunc: %w", err)
	}
	if err := tracechk.TraceOnly(t); err != nil {
		return nil, fmt.Errorf("%s; give a trace alone, whose refusals csdfrefusals finds", err.Error())
	}
	kind := refusals.Maximal
	if opts.Complement {
		kind = refusals.Complement
	}
	failures, reason, err := refusals.Failures(m, d, t.Events, alphabet, kind, opts.Count)
	if err != nil {
		return nil, fmt.Errorf("csdfrefusalscmd.NewMainFunc: %w", tracechkcli.OptionError(t.Name, err))
	}
	if reason != refusals.Complete {
		fmt.Fprintf(stderr, "%s: %s\n", t.Name, reasonText(reason, opts.Count))
	}
	return failures, nil
}

// reasonText says what reason means to a reader, count the bound -count
// gave.
func reasonText(reason refusals.Reason, count int) string {
	switch reason {
	case refusals.Truncated:
		return fmt.Sprintf("-count %d cut short the sets after the trace", count)
	case refusals.NoStableState:
		return "no state after the trace is stable, so it has no failure"
	case refusals.OnlyEmptyRefusal:
		return "every stable state after the trace accepts the whole alphabet, and the empty refusal cannot be written"
	case refusals.EveryRefusalNonFailure:
		return "no state after the trace is stable, so every refusal is a non-failure, and the least, the empty one, cannot be written"
	case refusals.NoNonFailure:
		return "a stable state after the trace refuses the whole alphabet, so no refusal is a non-failure"
	}
	panic(fmt.Sprintf("csdfrefusalscmd: unknown reason %d", reason))
}

// usage is the description -h prints before the lift's.
const usage = `Usage: csdfrefusals -o DIR [options] <diagram.puml|diagram.png|-> [trace.tsv ...]

Writes the refusals of the Composable State Diagram after each trace, as
failure TSVs for csdffailurechk, for checking stable-failures refinement by
hand. The diagram is read as csdffailurechk reads it, with every guard
true: tau steps are silent, a state is stable when it has no tau edge, and
a trace event, or an element of the alphabet, is performed by the edges
-match matches it with (exact by default, or prefix). The refusals are
therefore those of the diagram's structure; whether the diagram makes them
in fact is csdffailurechk's business. No obligation is stated here.

A trace is a trace TSV as csdftracechk reads it, with no refusal; one
stating refusals, or that no run performs even with every guard true, is
refused with exit status 1 before anything is written. After it the diagram
may be in a set Q of stable states, tau steps after the last event
included. A state q refuses R_q, the elements of the alphabet it has no
edge for. For each trace, in order, the files written are:

  default      a file per subset-maximal distinct R_q: (s, R_q) is a
               failure of the diagram with every guard true
  -complement  a file per minimal set X of elements meeting what each q
               accepts, the alphabet less R_q: no stable state after s
               refuses X, so (s, X) is no failure of the diagram with
               every guard true; a false guard may disable an edge or a
               tau edge and make it one, the obligation csdffailurechk
               -expect absent states

The sets of a trace are written in the order of the positions of their
elements in the alphabet, the elements of each in that order. Their number
under -complement may be exponential in the states of Q; -count bounds the
files written per trace (0, the default, for no bound), and standard error
says when it cut a trace short. A file states the
trace and, on its last event's row (on a row of no event for the empty
trace), the set in the column "refuse", its elements separated by single
spaces. Standard error says why a trace has no file: the empty set, which
cannot be written, is its only set (every state of Q accepts the whole
alphabet, or under -complement Q is empty), or it has no set (by default Q
is empty, or under -complement some state of Q refuses the whole
alphabet).

The alphabet is the diagram's events by default, an event per shape named
as csdfevents -fields names them. -alphabet gives elements separated by
semicolons, and -alphabet-tsv a single-column TSV of the column "event", an
element per row ("-" for standard input unless the diagram or -traces is
read from it), as csdftracesamp -alphabet and -alphabet-tsv take them; both
may be given and are joined. An element holding a space cannot be listed in
a refuse cell and is refused. Refusals range over visible events only: an
end edge ([*]) is no edge to csdffailurechk, so a state with nothing but
one refuses every element.

Each file is written into DIR, created if missing and required to be empty,
as t000001.tsv, t000002.tsv, ... across the traces, and standard output is a
TSV with the header "path" listing them, which csdffailurechk -traces reads
with the same -match. Writing stops quietly, exit status 0, when standard
output is closed, as by head.

The diagram may be "-" for standard input; traces must be files. -traces
gives a TSV of the column "path" listing trace TSVs, as csdftracechk -traces
takes it, "-" for standard input unless the diagram is.
`
