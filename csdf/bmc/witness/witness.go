// Package witness searches a model for witnesses of coverage items: for
// each edge and each end, a shortest trace covering it, as csdftracechk
// reads a trace, the candidates of csdfcoverselect.
package witness

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/bfs"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
)

// Witnesses are, of a model, a shortest trace covering each edge and each
// end, as csdftracechk reads a trace: its visible events, τ left out.
type Witnesses struct {
	// Edges are the traces of the edges, by index; nil for an edge no
	// state explored takes.
	Edges [][]string
	// Ends are the traces ending in a state with ✓, by its control state,
	// and EndOrder those control states in the order met.
	Ends     map[string][]string
	EndOrder []string
	// Truncated says the bound left states out.
	Truncated bool
}

// step is how the search first reached a state: the state before, -1 for
// an initial state, and the event as a trace writes it, "" for τ.
type step struct {
	prev  int
	event string
}

// search is the states met and how each was reached.
type search struct {
	edges    []model.Edge
	frontier *bfs.Frontier
	steps    []step
	found    Witnesses
}

// Search explores m breadth first, adding at most maxStates states, the
// pairs of jobs states asked at once, and keeps for each edge and each
// end the trace that first reaches it: a shortest one, in steps, ties
// broken by the order of exploration. The result is the same with any
// jobs. A pair whose values are not one per field of its edge, or a
// value an event cannot hold, is an error.
func Search(m model.Model, labels model.EdgeLabels, maxStates, jobs int) (*Witnesses, error) {
	edges := labels.Edges()
	x := &search{edges: edges, frontier: bfs.New(maxStates),
		found: Witnesses{Edges: make([][]string, len(edges)), Ends: map[string][]string{}}}
	initial, err := m.Initial()
	if err != nil {
		return nil, err
	}
	for _, s := range initial {
		if _, added := x.frontier.Seed(s); added {
			x.steps = append(x.steps, step{prev: -1})
		}
	}
	if err := bfs.Run(x.frontier, jobs, labels.LabelledTransitions, x.expand); err != nil {
		return nil, fmt.Errorf("witness.Search: %w", err)
	}
	x.found.Truncated = x.frontier.Truncated
	return &x.found, nil
}

// expand takes the pairs ls out of the state id.
func (x *search) expand(id int, ls []model.Labelled) error {
	for _, l := range ls {
		if l.Edge < 0 {
			c := x.frontier.State(id).Control
			if _, ok := x.found.Ends[c]; !ok {
				x.found.Ends[c] = x.trace(id)
				x.found.EndOrder = append(x.found.EndOrder, c)
			}
			continue
		}
		event, err := x.event(l)
		if err != nil {
			return err
		}
		s := step{prev: id, event: event}
		if x.found.Edges[l.Edge] == nil {
			x.found.Edges[l.Edge] = x.traceAfter(s)
		}
		if _, added := x.frontier.Add(l.Next); added {
			x.steps = append(x.steps, s)
		}
	}
	return nil
}

// trace is the trace reaching the state id.
func (x *search) trace(id int) []string {
	if id < 0 {
		return []string{}
	}
	return x.traceAfter(x.steps[id])
}

// traceAfter is the trace reaching the state before s, then s.
func (x *search) traceAfter(s step) []string {
	out := x.trace(s.prev)
	if s.event != "" {
		out = append(out, s.event)
	}
	return out
}

// eventOf is the event of e as the IR writes it.
func eventOf(e model.Edge) core.Event {
	fields := make([]core.Field, len(e.Fields))
	for i, f := range e.Fields {
		fields[i] = core.Field{Name: f.Name, Send: f.Send}
	}
	return core.Event{Channel: e.Channel, Fields: fields}
}

// event is l's event as csdftracechk reads it (core.FormatEvent), each
// value written as csdfirbmc writes it, "" for τ: an edge of the IR's
// channel tau.
func (x *search) event(l model.Labelled) (string, error) {
	e := eventOf(x.edges[l.Edge])
	if e.Channel == core.Tau {
		return "", nil
	}
	if len(l.Values) != len(e.Fields) {
		return "", fmt.Errorf("the pair %q of the edge #%d (%s) gives %d values for %d fields", l.Event, l.Edge, e.Label(), len(l.Values), len(e.Fields))
	}
	texts := make([]string, len(l.Values))
	for i, v := range l.Values {
		texts[i] = value.PythonStr(v)
	}
	return core.FormatEvent(e, texts)
}

// Write writes w under dir, a trace TSV each (tracechk.WriteTrace):
// start.tsv, the empty trace, edge-I.tsv for the edge I and end-S.tsv for
// the end at S; it lists their paths on stdout as a trace list TSV
// (tracechk.WriteTraceListTSV), and warns on stderr of each edge with no
// witness.
func Write(dir string, w *Witnesses, edges []model.Edge, maxStates int, stdout, stderr io.Writer) error {
	type file struct {
		name  string
		trace []string
	}
	files := []file{{"start.tsv", []string{}}}
	for i, t := range w.Edges {
		if t != nil {
			files = append(files, file{fmt.Sprintf("edge-%d.tsv", i), t})
		}
	}
	for _, c := range w.EndOrder {
		files = append(files, file{"end-" + c + ".tsv", w.Ends[c]})
	}
	paths := make([]string, len(files))
	for i, f := range files {
		paths[i] = filepath.Join(dir, f.name)
		if err := writeTrace(paths[i], f.trace); err != nil {
			return fmt.Errorf("witness.Write: %w", err)
		}
	}
	if err := tracechk.WriteTraceListTSV(stdout, paths); err != nil {
		return fmt.Errorf("witness.Write: %w", err)
	}
	for i, t := range w.Edges {
		if t != nil {
			continue
		}
		reason := ""
		if w.Truncated {
			reason = fmt.Sprintf(", --max-states %d leaving states out", maxStates)
		}
		fmt.Fprintf(stderr, "warning: edge #%d (%s) has no witness among the states explored%s\n", i, eventOf(edges[i]).Label(), reason)
	}
	return nil
}

// writeTrace writes the trace of events to the file path.
func writeTrace(path string, events []string) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}()
	return tracechk.WriteTrace(f, tracechk.Trace{Events: events})
}
