package godriver

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// tauChannel is the channel of a τ edge as the IR writes it.
const tauChannel = "tau"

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

// search is the states met, by number, and how each was reached.
type search struct {
	m       model.EdgeLabels
	edges   []model.Edge
	max     int
	visited *value.Visited
	states  []model.State
	steps   []step
	found   Witnesses
}

// SearchWitnesses explores m breadth first, adding at most maxStates
// states, the pairs of jobs states asked at once, and keeps for each edge
// and each end the trace that first reaches it: a shortest one, in steps,
// ties broken by the order of exploration. The result is the same with
// any jobs.
func SearchWitnesses(m model.Model, labels model.EdgeLabels, maxStates, jobs int) (*Witnesses, error) {
	edges := labels.Edges()
	x := &search{m: labels, edges: edges, max: maxStates, visited: value.NewVisited(value.NewInterner()),
		found: Witnesses{Edges: make([][]string, len(edges)), Ends: map[string][]string{}}}
	initial, err := m.Initial()
	if err != nil {
		return nil, err
	}
	for _, s := range initial {
		x.visit(s, step{prev: -1})
	}
	for id := 0; id < len(x.states); {
		end := min(len(x.states), id+jobs)
		pairs, err := labelledOf(labels, x.states[id:end])
		if err != nil {
			return nil, err
		}
		for i, ls := range pairs {
			x.expand(id+i, ls)
		}
		id = end
	}
	return &x.found, nil
}

// labelledOf are the labelled pairs out of each of states, asked at once.
func labelledOf(m model.EdgeLabels, states []model.State) ([][]model.Labelled, error) {
	out := make([][]model.Labelled, len(states))
	errs := make([]error, len(states))
	var wg sync.WaitGroup
	for i, s := range states {
		wg.Go(func() { out[i], errs[i] = m.LabelledTransitions(s) })
	}
	wg.Wait()
	return out, errors.Join(errs...)
}

// expand takes the pairs ls out of the state id.
func (x *search) expand(id int, ls []model.Labelled) {
	for _, l := range ls {
		if l.Edge < 0 {
			c := x.states[id].Control
			if _, ok := x.found.Ends[c]; !ok {
				x.found.Ends[c] = x.trace(id)
				x.found.EndOrder = append(x.found.EndOrder, c)
			}
			continue
		}
		s := step{prev: id, event: x.event(l)}
		if x.found.Edges[l.Edge] == nil {
			x.found.Edges[l.Edge] = x.traceAfter(s)
		}
		if _, ok := x.visited.Find(l.Next.Key()); ok {
			continue
		}
		if len(x.states) >= x.max {
			x.found.Truncated = true
			continue
		}
		x.visit(l.Next, s)
	}
}

func (x *search) visit(s model.State, p step) {
	if _, added := x.visited.Add(s.Key()); added {
		x.states = append(x.states, s)
		x.steps = append(x.steps, p)
	}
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

// event is l's event as csdftracechk reads it: its channel, then ? or !
// and the value of each field, "" for τ. A value whose text a trace
// cannot hold, holding ?, !, a quote or a white space other than a space,
// is written as the field's name, which matches its edge alike.
func (x *search) event(l model.Labelled) string {
	e := x.edges[l.Edge]
	if e.Channel == tauChannel || l.Event == model.Tau {
		return ""
	}
	var sb strings.Builder
	sb.WriteString(e.Channel)
	for i, f := range e.Fields {
		if f.Send {
			sb.WriteString("!")
		} else {
			sb.WriteString("?")
		}
		text := ""
		if i < len(l.Values) && l.Values[i] != nil {
			text = strings.TrimSpace(value.PythonStr(l.Values[i]))
		}
		if text == "" || strings.ContainsAny(text, "?!\"\t\r\n") {
			text = f.Name
		}
		sb.WriteString(text)
	}
	return sb.String()
}

// label is e as a diagram writes it.
func label(e model.Edge) string {
	var sb strings.Builder
	sb.WriteString(e.Channel)
	for _, f := range e.Fields {
		if f.Send {
			sb.WriteString("!")
		} else {
			sb.WriteString("?")
		}
		sb.WriteString(f.Name)
	}
	return sb.String()
}

// prepareDir makes dir, refusing one that is there and not empty.
func prepareDir(dir string) error {
	entries, err := os.ReadDir(dir)
	if err == nil && len(entries) > 0 {
		return fmt.Errorf("--witness: %s is not empty", dir)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("--witness: %w", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("--witness: %w", err)
	}
	return nil
}

// writeWitnesses writes w under dir, a trace TSV each: start.tsv, the
// empty trace, edge-I.tsv for the edge I and end-S.tsv for the end at S;
// it lists their paths on stdout as csdftracechk's -traces reads them, and
// warns on stderr of each edge with no witness.
func writeWitnesses(dir string, w *Witnesses, edges []model.Edge, maxStates int, stdout, stderr io.Writer) error {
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
	var list strings.Builder
	list.WriteString("path\n")
	for _, f := range files {
		path := filepath.Join(dir, f.name)
		body := "event\n" + strings.Join(append(f.trace, ""), "\n")
		if len(f.trace) == 0 {
			body = "event\n"
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			return fmt.Errorf("--witness: %w", err)
		}
		list.WriteString(path + "\n")
	}
	if _, err := io.WriteString(stdout, list.String()); err != nil {
		return err
	}
	for i, t := range w.Edges {
		if t != nil {
			continue
		}
		reason := ""
		if w.Truncated {
			reason = fmt.Sprintf(", --max-states %d leaving states out", maxStates)
		}
		fmt.Fprintf(stderr, "warning: edge #%d (%s) has no witness among the states explored%s\n", i, label(edges[i]), reason)
	}
	return nil
}

// mainWitness searches the witnesses of m and writes them under dir; the
// exit status: 0 when written, 2 when m lacks the edge labels or the search
// failed.
func mainWitness(o *options, stdout, stderr io.Writer, m model.Model) int {
	labels, ok := m.(model.EdgeLabels)
	if !ok {
		fmt.Fprintln(stderr, "--witness: the model has no part of the edge labels")
		return 2
	}
	if err := prepareDir(o.witness); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	w, err := SearchWitnesses(m, labels, o.maxStates, o.jobs)
	if err == nil {
		err = writeWitnesses(o.witness, w, labels.Edges(), o.maxStates, stdout, stderr)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	return 0
}
