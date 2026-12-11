// Package witness searches a model for witnesses of coverage items: for
// each edge and each end, a shortest trace covering it, as csdftracechk
// reads a trace, the candidates of csdfcoverselect.
package witness

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/bfs"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lts"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracedir"
)

// Witnesses are, of a model, a shortest trace covering each edge and each
// end, as csdftracechk reads a trace: its visible events, τ left out.
type Witnesses struct {
	// Edges are the traces of the edges, by index; nil for an edge no
	// state explored takes.
	Edges []*tracechk.Trace
	// Ends are the traces ending in ✓ from a state with ✓, by its control
	// state, and EndOrder those control states in the order met.
	Ends     map[string]tracechk.Trace
	EndOrder []string
	// Silent are the edges of τ neither a visible event nor ✓ follows among
	// the states explored: csdfircover traces counts no step after the last
	// event of a trace.
	Silent []int
	// Truncated says the bound left states out.
	Truncated bool
}

// search is the witnesses found so far.
type search struct {
	ctx   context.Context
	m     model.Model
	max   int
	jobs  int
	edges []model.Edge
	taus  []tauStep
	found Witnesses
}

// Search explores m breadth first, asking its parts with ctx, adding at most maxStates states, the
// pairs of jobs states asked at once, and keeps for each edge and each
// end the trace that first reaches it: a shortest one, in steps, ties
// broken by the order of exploration. A witness of an edge of τ goes on
// to the visible event or ✓ that follows it first, after τ steps alone,
// and one of an end is a trace reaching its state, then ✓, so that
// csdfircover traces counts it. The result is the same with
// any jobs. A pair whose values are not one per field of its edge, or a
// value an event cannot hold, is an error. It is the breadth-first
// traversal (bfs.Traverse), the visitor of the edges a state takes
// (search.visit) and the folder of the witnesses (search.fold).
func Search(ctx context.Context, m model.Model, maxStates, jobs int) (*Witnesses, error) {
	edges := m.Edges()
	x := &search{ctx: ctx, m: m, max: maxStates, jobs: jobs, edges: edges,
		found: Witnesses{Edges: make([]*tracechk.Trace, len(edges)), Ends: map[string]tracechk.Trace{}}}
	initial, err := m.Initial(ctx)
	if err != nil {
		return nil, err
	}
	r, err := bfs.Traverse(initial, maxStates, jobs, bfs.AsItIs, x.transitions, follow, bfs.Every[model.Labelled], x.visit, x.fold)
	if err != nil {
		return nil, fmt.Errorf("witness.Search: %w", err)
	}
	if err := x.extendTaus(); err != nil {
		return nil, fmt.Errorf("witness.Search: %w", err)
	}
	x.found.Truncated = r.Truncated
	return &x.found, nil
}

// transitions are the pairs out of s, asked of x.m with x.ctx.
func (x *search) transitions(s model.State) ([]model.Labelled, error) {
	return x.m.LabelledTransitions(x.ctx, s, model.Own(x.m))
}

// follow is the state l leads to, none after ✓.
func follow(l model.Labelled) (model.State, bool) { return l.Next, l.Edge >= 0 }

// take is a pair out of a state as the search sees it: the pair, and the
// event as a trace writes it, ✓ for ✓ and "" for τ.
type take struct {
	model.Labelled
	event string
}

// hop is a pair taken out of the state from.
type hop struct {
	from model.State
	take
}

// visit answers the pairs ls as the search sees them; called from several
// goroutines at once, it only reads x's edges, which no fold changes.
func (x *search) visit(_ model.State, ls []model.Labelled) ([]take, error) {
	out := make([]take, len(ls))
	for i, l := range ls {
		var err error
		if out[i], err = x.take(l); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// take is the pair l as the search sees it.
func (x *search) take(l model.Labelled) (take, error) {
	if l.Edge < 0 {
		return take{Labelled: l, event: lts.Tick}, nil
	}
	event, err := x.event(l)
	return take{Labelled: l, event: event}, err
}

// fold records the witnesses the pairs ts out of the state id give.
func (x *search) fold(id int, ts []take, r *bfs.Record[model.Labelled]) error {
	for _, t := range ts {
		if t.Edge < 0 {
			if err := x.end(id, t, r); err != nil {
				return err
			}
			continue
		}
		if x.found.Edges[t.Edge] != nil {
			continue
		}
		hops, err := x.hops(id, r)
		if err != nil {
			return err
		}
		hops = append(hops, hop{from: r.State(id), take: t})
		if t.event == "" {
			x.taus = append(x.taus, tauStep{hops: hops})
			x.found.Edges[t.Edge] = &tracechk.Trace{}
			continue
		}
		x.found.Edges[t.Edge] = new(x.trace(hops))
	}
	return nil
}

// end records the witness of the end at the state id, which has ✓, the
// pair tick: the trace reaching it, then ✓.
func (x *search) end(id int, tick take, r *bfs.Record[model.Labelled]) error {
	c := r.State(id).Control
	if _, ok := x.found.Ends[c]; ok {
		return nil
	}
	hops, err := x.hops(id, r)
	if err != nil {
		return err
	}
	x.found.Ends[c] = x.trace(append(hops, hop{from: r.State(id), take: tick}))
	x.found.EndOrder = append(x.found.EndOrder, c)
	return nil
}

// tauStep is the witness of an edge of τ so far: the pairs taken up to
// its own, the last.
type tauStep struct {
	hops []hop
}

// next is the state after the step of τ.
func (t tauStep) next() model.State { return t.hops[len(t.hops)-1].Next }

// errFollowed stops the search for the event following a τ step.
var errFollowed = errors.New("followed")

// extendTaus makes the witness of each edge of τ go on to the visible
// event or ✓ that follows it first, after τ steps alone, within the bound;
// an edge neither follows has no witness and is Silent. It is the
// breadth-first traversal from the state after the τ step, stopped by the
// folder at the first state taking a visible event or ✓.
func (x *search) extendTaus() error {
	for _, t := range x.taus {
		var visible []hop
		fold := func(id int, ts []take, r *bfs.Record[model.Labelled]) error {
			for _, tk := range ts {
				if tk.event == "" {
					continue
				}
				hops, err := x.hops(id, r)
				if err != nil {
					return err
				}
				visible = append(hops, hop{from: r.State(id), take: tk})
				return errFollowed
			}
			return nil
		}
		_, err := bfs.Traverse([]model.State{t.next()}, x.max, x.jobs, bfs.AsItIs, x.transitions, follow, bfs.Every[model.Labelled], x.visit, fold)
		if err != nil && !errors.Is(err, errFollowed) {
			return err
		}
		edge := t.hops[len(t.hops)-1].Edge
		if visible == nil {
			x.found.Edges[edge] = nil
			x.found.Silent = append(x.found.Silent, edge)
			continue
		}
		x.found.Edges[edge] = new(x.trace(append(slices.Clip(t.hops), visible...)))
	}
	return nil
}

// hops are the pairs of the path the traversal first reached the state
// id by, each with the state it is taken out of.
func (x *search) hops(id int, r *bfs.Record[model.Labelled]) ([]hop, error) {
	var out []hop
	for step := r.Step(id); step.Prev >= 0; step = r.Step(step.Prev) {
		t, err := x.take(step.By)
		if err != nil {
			return nil, err
		}
		out = append(out, hop{from: r.State(step.Prev), take: t})
	}
	slices.Reverse(out)
	return out, nil
}

// trace is the trace of hops: their visible events and ✓.
func (x *search) trace(hops []hop) tracechk.Trace {
	out := tracechk.Trace{Events: []string{}}
	for _, h := range hops {
		if h.event != "" {
			out.Events = append(out.Events, h.event)
		}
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

// Write writes w under dir, a trace JSON each (tracechk.WriteJSON):
// start.json, the empty trace, edge-I.json for the edge I and end-S.json for
// the end at S; it lists their paths on stdout as a trace list TSV
// (tracechk.WriteTraceListTSV).
func Write(dir string, w *Witnesses, stdout io.Writer) error {
	type file struct {
		name  string
		trace tracechk.Trace
	}
	files := []file{{"start.json", tracechk.Trace{Events: []string{}}}}
	for i, t := range w.Edges {
		if t != nil {
			files = append(files, file{fmt.Sprintf("edge-%d.json", i), *t})
		}
	}
	for _, c := range w.EndOrder {
		files = append(files, file{"end-" + c + ".json", w.Ends[c]})
	}
	tw := tracedir.NewWriter(dir, stdout)
	for _, f := range files {
		if err := tw.Write(f.name, f.trace); err != nil {
			return fmt.Errorf("witness.Write: %w", err)
		}
	}
	if err := tw.Flush(); err != nil {
		return fmt.Errorf("witness.Write: %w", err)
	}
	return nil
}

// Warnings are the warnings of w, a line each, of each of the edges with
// no witness, telling of the bound maxStates when it left states out.
func (w *Witnesses) Warnings(edges []model.Edge, maxStates int) []string {
	reason := ""
	if w.Truncated {
		reason = fmt.Sprintf(", --max-states %d leaving states out", maxStates)
	}
	out := []string{}
	for i, t := range w.Edges {
		switch {
		case slices.Contains(w.Silent, i):
			out = append(out, fmt.Sprintf("warning: edge #%d (%s) has no witness: neither a visible event nor ✓ follows it among the states explored%s", i, eventOf(edges[i]).Label(), reason))
		case t == nil:
			out = append(out, fmt.Sprintf("warning: edge #%d (%s) has no witness among the states explored%s", i, eventOf(edges[i]).Label(), reason))
		}
	}
	return out
}
