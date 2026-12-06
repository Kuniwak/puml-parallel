// Package witness searches a model for witnesses of coverage items: for
// each edge and each end, a shortest trace covering it, as csdftracechk
// reads a trace, the candidates of csdfcoverselect.
package witness

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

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
	// Silent are the edges of τ no visible event follows among the states
	// explored, and EndsAfterTau the control states with ✓ every trace
	// found reaches by a τ step last, in the order met: csdfircover traces
	// counts neither the steps nor the end after the last event.
	Silent       []int
	EndsAfterTau []string
	// Truncated says the bound left states out.
	Truncated bool
}

// search is the witnesses found so far.
type search struct {
	labels model.EdgeLabels
	max    int
	jobs   int
	edges  []model.Edge
	taus   []tauStep
	found  Witnesses
}

// Search explores m breadth first, adding at most maxStates states, the
// pairs of jobs states asked at once, and keeps for each edge and each
// end the trace that first reaches it: a shortest one, in steps, ties
// broken by the order of exploration. A witness of an edge of τ goes on
// to the visible event that follows it first, after τ steps alone, and
// one of an end is a trace reaching its state by a visible event last, or
// none, so that csdfircover traces counts it. The result is the same with
// any jobs. A pair whose values are not one per field of its edge, or a
// value an event cannot hold, is an error. It is the breadth-first
// traversal (bfs.Traverse), the visitor of the edges a state takes
// (search.visit) and the folder of the witnesses (search.fold).
func Search(m model.Model, labels model.EdgeLabels, maxStates, jobs int) (*Witnesses, error) {
	edges := labels.Edges()
	x := &search{labels: labels, max: maxStates, jobs: jobs, edges: edges,
		found: Witnesses{Edges: make([][]string, len(edges)), Ends: map[string][]string{}}}
	initial, err := m.Initial()
	if err != nil {
		return nil, err
	}
	r, err := bfs.Traverse(initial, maxStates, jobs, labels.LabelledTransitions, follow, x.visit, x.fold)
	if err != nil {
		return nil, fmt.Errorf("witness.Search: %w", err)
	}
	for _, c := range x.found.EndsAfterTau {
		delete(x.found.Ends, c)
	}
	x.found.EndsAfterTau = slices.DeleteFunc(x.found.EndsAfterTau, func(c string) bool { return slices.Contains(x.found.EndOrder, c) })
	if err := x.extendTaus(); err != nil {
		return nil, fmt.Errorf("witness.Search: %w", err)
	}
	x.found.Truncated = r.Truncated
	return &x.found, nil
}

// follow is the state l leads to, none after ✓.
func follow(l model.Labelled) (model.State, bool) { return l.Next, l.Edge >= 0 }

// take is a pair out of a state as the search sees it: its edge, -1 for
// ✓, the event as a trace writes it, "" for τ, and the state after it.
type take struct {
	edge  int
	event string
	next  model.State
}

// visit answers the pairs ls as the search sees them; called from several
// goroutines at once, it only reads x's edges, which no fold changes.
func (x *search) visit(_ model.State, ls []model.Labelled) ([]take, error) {
	out := make([]take, len(ls))
	for i, l := range ls {
		out[i] = take{edge: l.Edge, next: l.Next}
		if l.Edge < 0 {
			continue
		}
		var err error
		if out[i].event, err = x.event(l); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// fold records the witnesses the pairs ts out of the state id give.
func (x *search) fold(id int, ts []take, r *bfs.Record[model.Labelled]) error {
	for _, t := range ts {
		if t.edge < 0 {
			if err := x.end(id, r); err != nil {
				return err
			}
			continue
		}
		if x.found.Edges[t.edge] != nil {
			continue
		}
		trace, err := x.trace(id, r)
		if err != nil {
			return err
		}
		if t.event == "" {
			x.taus = append(x.taus, tauStep{edge: t.edge, next: t.next})
		} else {
			trace = append(trace, t.event)
		}
		x.found.Edges[t.edge] = trace
	}
	return nil
}

// end records the end at the state id, which has ✓: its witness when a
// visible event, or none, reaches it last, and that it is reached after
// τ otherwise.
func (x *search) end(id int, r *bfs.Record[model.Labelled]) error {
	c := r.State(id).Control
	if _, ok := x.found.Ends[c]; ok {
		return nil
	}
	if s := r.Step(id); s.Prev >= 0 && x.isTau(s.By) {
		if !slices.Contains(x.found.EndsAfterTau, c) {
			x.found.EndsAfterTau = append(x.found.EndsAfterTau, c)
		}
		return nil
	}
	trace, err := x.trace(id, r)
	if err != nil {
		return err
	}
	x.found.Ends[c] = trace
	x.found.EndOrder = append(x.found.EndOrder, c)
	return nil
}

// tauStep is the step of an edge of τ its witness ends in: the edge and
// the state after it.
type tauStep struct {
	edge int
	next model.State
}

// errFollowed stops the search for the event following a τ step.
var errFollowed = errors.New("followed")

// extendTaus makes the witness of each edge of τ go on to the visible
// event that follows it first, after τ steps alone, within the bound; an
// edge no visible event follows has no witness and is Silent. It is the
// breadth-first traversal from the state after the τ step, stopped by the
// folder at the first state taking a visible event.
func (x *search) extendTaus() error {
	for _, t := range x.taus {
		var visible string
		fold := func(_ int, ts []take, _ *bfs.Record[model.Labelled]) error {
			for _, tk := range ts {
				if tk.event != "" {
					visible = tk.event
					return errFollowed
				}
			}
			return nil
		}
		_, err := bfs.Traverse([]model.State{t.next}, x.max, x.jobs, x.labels.LabelledTransitions, follow, x.visit, fold)
		if err != nil && !errors.Is(err, errFollowed) {
			return err
		}
		if visible == "" {
			x.found.Edges[t.edge] = nil
			x.found.Silent = append(x.found.Silent, t.edge)
			continue
		}
		x.found.Edges[t.edge] = append(x.found.Edges[t.edge], visible)
	}
	return nil
}

// isTau says l is a pair of an edge of τ.
func (x *search) isTau(l model.Labelled) bool {
	return l.Edge >= 0 && x.edges[l.Edge].Channel == core.Tau
}

// trace is the trace reaching the state id: the visible events of the
// path the traversal first reached it by.
func (x *search) trace(id int, r *bfs.Record[model.Labelled]) ([]string, error) {
	out := []string{}
	for _, l := range r.Path(id) {
		event, err := x.event(l)
		if err != nil {
			return nil, err
		}
		if event != "" {
			out = append(out, event)
		}
	}
	return out, nil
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
	reason := ""
	if w.Truncated {
		reason = fmt.Sprintf(", --max-states %d leaving states out", maxStates)
	}
	for i, t := range w.Edges {
		switch {
		case slices.Contains(w.Silent, i):
			fmt.Fprintf(stderr, "warning: edge #%d (%s) has no witness: no visible event follows it among the states explored%s\n", i, eventOf(edges[i]).Label(), reason)
		case t == nil:
			fmt.Fprintf(stderr, "warning: edge #%d (%s) has no witness among the states explored%s\n", i, eventOf(edges[i]).Label(), reason)
		}
	}
	for _, c := range w.EndsAfterTau {
		fmt.Fprintf(stderr, "warning: the end at %s has no witness: every trace found reaching it takes a tau step last, after which csdfircover traces counts no end%s\n", c, reason)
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
