package tracechk

import (
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// Match decides whether an event of the trace is a given event of the
// diagram. Events of a trace are text, so the rules shipped here are
// deliberately simple; anything richer is for sed or qhs to do to the trace
// before it gets here, or for a caller to supply.
type Match func(diagramEvent core.Event, traceEvent string) bool

// MatchExact accepts an event of the trace as an event of the diagram when
// it has its shape (core.Event.SameShape): its channel, and a field of each
// direction in order, each written ?x or !x, where x is the field's name or
// the value it carries, which the check does not read (core.ParseEvent). So
// insert?coin and insert?3 are both the event of insert?coin. A trace event
// that is no event, such as insert?, matches nothing.
func MatchExact(diagramEvent core.Event, traceEvent string) bool {
	e, err := core.ParseEvent(traceEvent)
	return err == nil && e.SameShape(diagramEvent)
}

// MatchPrefix accepts an event of the trace as an event of the diagram when
// it has the shape of its channel and of its first fields, so a trace
// stripped of its fields (insert) matches the event of insert?coin. A
// prefix stops at the boundaries of the channel and of each field: ins is no
// prefix of insert.
func MatchPrefix(diagramEvent core.Event, traceEvent string) bool {
	e, err := core.ParseEvent(traceEvent)
	if err != nil || len(e.Fields) > len(diagramEvent.Fields) {
		return false
	}
	return e.SameShape(core.Event{Channel: diagramEvent.Channel, Fields: diagramEvent.Fields[:len(e.Fields)]})
}

// Trace is one event sequence to check, named after where it came from,
// with the events the diagram refuses at points along it.
type Trace struct {
	Name     string
	Events   []string
	Refusals []Refusal
}

// Refusal states that the diagram, after the first After events of a trace,
// may refuse every one of Events, in the stable-failures sense: it may then
// be in a stable state with no edge for any of them.
type Refusal struct {
	After  int
	Events []string
}

// Path is one way the diagram performs a prefix of the trace: the edges it
// takes in order, tau edges included, from the start state.
type Path []core.Edge

// PrefixPath is a Path together with what the diagram can do where it ends.
// Dst is stable exactly when none of Taus is enabled, and it can perform the
// next event of the trace exactly when some edge of Next is enabled.
type PrefixPath struct {
	Path Path
	Dst  string
	Taus []core.Edge
	Next []core.Edge
}

// Step is one event of the trace and every way the diagram can have performed
// the prefix before it. The trace is a trace of the diagram only if, along every
// path whose clauses hold, the state reached either is unstable or can
// perform Event.
type Step struct {
	Index int
	Event string
	Paths []PrefixPath
}

// Rejection says where the trace stops being one, even with every guard true:
// after Index events, the diagram may be in a stable state that has no edge for
// Event, so it may refuse Event there; under ReadingMay, no state it may be in
// has an edge for Event, so no run performs the trace.
type Rejection struct {
	Index int
	Event string
	// States are the states the diagram may be in before Event, tau-closed
	// and sorted.
	States []string
	// Refusing are the stable ones among them with no edge for Event, sorted.
	// It is empty only when nothing can perform Event and no state is stable,
	// i.e. the diagram diverges instead.
	Refusing []string
	// Enabled are the visible events the refusing states can perform, sorted;
	// under ReadingMay, those any of States can.
	Enabled []string
	// Paths are the ways the diagram reaches a refusing state. The refusal is
	// real unless the clauses along every one of them are unsatisfiable.
	// Under ReadingMay there are none: no state of States can perform Event,
	// so the rejection holds whatever the clauses.
	Paths []PrefixPath
}

// RefusalStep is one refusal of the trace and every way the diagram can have
// performed the prefix before it into a stable state with no edge for any of
// its events, every guard taken as true, stability included (a tau edge is
// one, whatever its guard). The refusal holds only if, along some of them,
// the clauses can all hold.
//
// When there is no such way, the refusal is not shown with every guard
// true, and Conditional are the tau edges and edges for its events, each with
// a guard or a post, out of the states the diagram may be in that have no
// such edge with neither: the refusal can hold only if every such edge out
// of one of those states is disabled.
type RefusalStep struct {
	Refusal     Refusal
	Paths       []PrefixPath
	Conditional []core.Edge
}

// Shown says whether the diagram makes the refusal with every guard true.
func (rs RefusalStep) Shown() bool { return len(rs.Paths) > 0 }

// Unrefused says which refusal of the trace the diagram cannot make
// whatever its guards: after its prefix every state the diagram may be in
// with every guard true has a tau edge or edge for one of its events with
// neither a guard nor a post, which is surely enabled. A false guard only
// removes states, so none can refuse them.
type Unrefused struct {
	Refusal Refusal
	// States are the states the diagram may be in after the prefix,
	// tau-closed and sorted.
	States []string
	// Stable are the stable ones among them, sorted; each has a surely enabled
	// edge for some event of the refusal.
	Stable []string
}

// Result is the verdict on one trace: when it is accepted, its steps under
// ReadingMust or its runs under ReadingMay, and its refusal steps; or where
// it was rejected or which refusal the diagram cannot make whatever its
// guards.
type Result struct {
	Trace   Trace
	Reading Reading
	Steps   []Step
	// Runs are, under ReadingMay, the paths performing the whole trace (Runs).
	// The trace is a trace of the diagram iff, along some of them, the
	// clauses can all hold.
	Runs      []Path
	Refused   []RefusalStep
	Rejection *Rejection
	Unrefused *Unrefused
}

// Accepted reports whether the trace passed the check with every guard true.
func (r Result) Accepted() bool { return r.Rejection == nil && r.Unrefused == nil }

// CheckAll checks every trace against d under m and reading, in order.
func CheckAll(m Match, reading Reading, d *core.Diagram, traces []Trace) []Result {
	results := make([]Result, 0, len(traces))
	for _, trace := range traces {
		results = append(results, Check(m, reading, d, trace))
	}
	return results
}

// AnyRejected reports whether some result is a rejection.
func AnyRejected(results []Result) bool {
	return slices.ContainsFunc(results, func(r Result) bool { return !r.Accepted() })
}

// Present reports whether the diagram performs the trace and makes each of
// its refusals with every guard true: it is accepted and every refusal is
// shown.
func (r Result) Present() bool {
	return r.Accepted() && !slices.ContainsFunc(r.Refused, func(rs RefusalStep) bool { return !rs.Shown() })
}

// AnyPresent reports whether some result is present.
func AnyPresent(results []Result) bool {
	return slices.ContainsFunc(results, Result.Present)
}

// graph is the edges of a diagram by source, in the order the diagram lists
// them.
type graph map[string][]core.Edge

func graphOf(d *core.Diagram) graph {
	g := graph{}
	for _, e := range d.Edges {
		g[e.Src] = append(g[e.Src], e)
	}
	return g
}

func (g graph) taus(s string) []core.Edge {
	var ts []core.Edge
	for _, e := range g[s] {
		if e.Event.Channel == core.Tau {
			ts = append(ts, e)
		}
	}
	return ts
}

func (g graph) next(m Match, s, event string) []core.Edge {
	var ns []core.Edge
	for _, e := range g[s] {
		if e.Event.Channel != core.Tau && m(e.Event, event) {
			ns = append(ns, e)
		}
	}
	return ns
}

func (g graph) tauClosure(states map[string]bool) map[string]bool {
	out := map[string]bool{}
	var todo []string
	for s := range states {
		out[s] = true
		todo = append(todo, s)
	}
	for len(todo) > 0 {
		s := todo[0]
		todo = todo[1:]
		for _, e := range g.taus(s) {
			if !out[e.Dst] {
				out[e.Dst] = true
				todo = append(todo, e.Dst)
			}
		}
	}
	return out
}

// Check reports whether t is a trace of d under reading, taking every guard
// as true. Under ReadingMust, for every prefix, no stable state the diagram
// may reach by performing it refuses the next event: the reading under which
// an environment offering the events one at a time is guaranteed to have each
// accepted. Under ReadingMay, some run performs the whole trace, so a
// nondeterministic branch that gets stuck does not count against it. Under
// either, each refusal of t must be one some stable state the diagram may be
// in after its prefix can make, which makes (prefix, events) a failure of d.
//
// A path never repeats a state within one run of tau edges, so a tau cycle
// yields finitely many paths, and paths that would go round one are left out.
// The clauses are not evaluated here; the result carries them so that the
// caller can state the obligation.
func Check(m Match, reading Reading, d *core.Diagram, t Trace) Result {
	g := graphOf(d)
	trace := t.Events

	states := g.tauClosure(map[string]bool{d.Init: true})
	for i := 0; ; i++ {
		if u := g.unrefused(m, states, t.Refusals, i); u != nil {
			return Result{Trace: t, Reading: reading, Unrefused: u}
		}
		if i == len(trace) {
			break
		}
		event := trace[i]
		next := map[string]bool{}
		refusing := map[string]bool{}
		for s := range states {
			ns := g.next(m, s, event)
			for _, e := range ns {
				next[e.Dst] = true
			}
			if len(ns) == 0 && len(g.taus(s)) == 0 {
				refusing[s] = true
			}
		}
		if reading == ReadingMay && len(next) == 0 {
			return Result{Trace: t, Reading: reading, Rejection: &Rejection{
				Index:    i,
				Event:    event,
				States:   sorted(states),
				Refusing: sorted(refusing),
				Enabled:  enabledEvents(states, g),
			}}
		}
		if reading == ReadingMust && (len(refusing) > 0 || len(next) == 0) {
			paths := prefixPaths(m, d, g, trace, i+1)[i]
			if len(refusing) > 0 {
				paths = slices.DeleteFunc(paths, func(p PrefixPath) bool { return !refusing[p.Dst] })
			}
			return Result{Trace: t, Reading: reading, Rejection: &Rejection{
				Index:    i,
				Event:    event,
				States:   sorted(states),
				Refusing: sorted(refusing),
				Enabled:  enabledEvents(refusing, g),
				Paths:    paths,
			}}
		}
		states = g.tauClosure(next)
	}

	byIndex := prefixPaths(m, d, g, trace, len(trace)+1)
	var steps []Step
	var runs []Path
	switch reading {
	case ReadingMay:
		runs = Runs(m, d, trace)
	default:
		steps = make([]Step, 0, len(trace))
		for i, event := range trace {
			steps = append(steps, Step{Index: i, Event: event, Paths: byIndex[i]})
		}
	}
	var refused []RefusalStep
	for _, r := range t.Refusals {
		paths := slices.DeleteFunc(slices.Clone(byIndex[r.After]), func(p PrefixPath) bool {
			return !g.refuses(m, p.Dst, r.Events)
		})
		rs := RefusalStep{Refusal: r, Paths: paths}
		if len(paths) == 0 {
			rs.Paths = nil
			rs.Conditional = g.conditionalBlockers(m, statesAt(byIndex[r.After]), r.Events)
		}
		refused = append(refused, rs)
	}
	return Result{Trace: t, Reading: reading, Steps: steps, Runs: runs, Refused: refused}
}

// refuses says whether s is stable and has no edge for any of events.
func (g graph) refuses(m Match, s string, events []string) bool {
	if len(g.taus(s)) > 0 {
		return false
	}
	return !slices.ContainsFunc(events, func(event string) bool { return len(g.next(m, s, event)) > 0 })
}

// unrefused is the first refusal of refusals after the first i events that
// no state of states, those the diagram may be in then, can make whatever
// its guards; nil when there is none.
func (g graph) unrefused(m Match, states map[string]bool, refusals []Refusal, i int) *Unrefused {
	for _, r := range refusals {
		if r.After != i {
			continue
		}
		all, stable, refusing := g.refusingStates(m, states, r.Events)
		if len(refusing) == 0 && len(g.conditionalBlockers(m, all, r.Events)) == 0 {
			return &Unrefused{Refusal: r, States: all, Stable: stable}
		}
	}
	return nil
}

// blockers are the edges out of s that keep it from refusing events: its
// tau edges and its edges for any of them.
func (g graph) blockers(m Match, s string, events []string) []core.Edge {
	var bs []core.Edge
	for _, e := range g[s] {
		if e.Event.Channel == core.Tau || slices.ContainsFunc(events, func(x string) bool { return m(e.Event, x) }) {
			bs = append(bs, e)
		}
	}
	return bs
}

// conditionalBlockers are the blockers of the states of states, in order, that
// have no surely enabled blocker, one with neither a guard nor a post: each
// of those states refuses events if all its blockers are disabled.
func (g graph) conditionalBlockers(m Match, states []string, events []string) []core.Edge {
	var conditional []core.Edge
	for _, s := range states {
		bs := g.blockers(m, s, events)
		if slices.ContainsFunc(bs, func(e core.Edge) bool { return len(e.Guard.Conjuncts) == 0 && len(e.Post.Conjuncts) == 0 }) {
			continue
		}
		conditional = append(conditional, bs...)
	}
	return conditional
}

// statesAt are the states paths end in, sorted, without repeats.
func statesAt(paths []PrefixPath) []string {
	states := map[string]bool{}
	for _, p := range paths {
		states[p.Dst] = true
	}
	return sorted(states)
}

// prefixPaths enumerates, for every i < upto, the paths performing the first i
// events of the trace, in a deterministic depth-first order; upto is at most
// one more than the events of the trace, and a path performing them all has
// no Next.
func prefixPaths(m Match, d *core.Diagram, g graph, trace []string, upto int) [][]PrefixPath {
	byIndex := make([][]PrefixPath, upto)
	walk(m, d, g, trace, upto-1, func(s string, i int, path Path) {
		p := PrefixPath{Path: slices.Clone(path), Dst: s, Taus: g.taus(s)}
		if i < len(trace) {
			p.Next = g.next(m, s, trace[i])
		}
		byIndex[i] = append(byIndex[i], p)
	})
	return byIndex
}

// walk visits, in a deterministic depth-first order, every path from the start
// state performing the first i events of the trace for every i <= last,
// with s the state it ends in. A path never repeats a state within one run of
// tau edges.
func walk(m Match, d *core.Diagram, g graph, trace []string, last int, visit func(s string, i int, path Path)) {
	var extend func(s string, i int, path Path, tauSeen map[string]bool)
	extend = func(s string, i int, path Path, tauSeen map[string]bool) {
		visit(s, i, path)
		for _, e := range g[s] {
			switch {
			case e.Event.Channel == core.Tau:
				if tauSeen[e.Dst] {
					continue
				}
				tauSeen[e.Dst] = true
				extend(e.Dst, i, append(path, e), tauSeen)
				delete(tauSeen, e.Dst)
			case i < last && m(e.Event, trace[i]):
				extend(e.Dst, i+1, append(path, e), map[string]bool{e.Dst: true})
			}
		}
	}
	if last >= 0 {
		extend(d.Init, 0, nil, map[string]bool{d.Init: true})
	}
}

func sorted(states map[string]bool) []string {
	ss := make([]string, 0, len(states))
	for s := range states {
		ss = append(ss, s)
	}
	slices.Sort(ss)
	return ss
}

func enabledEvents(states map[string]bool, g graph) []string {
	seen := map[string]bool{}
	for s := range states {
		for _, e := range g[s] {
			if e.Event.Channel != core.Tau {
				seen[e.Event.Label()] = true
			}
		}
	}
	if len(seen) == 0 {
		return nil
	}
	return sorted(seen)
}

// RefusingStates are, every guard taken as true, the states the diagram may
// be in after performing prefix, tau edges followed after each event and
// after the last; the stable ones among them (no tau edge); and the stable
// ones with no edge for any of events. All are sorted, and empty when the
// diagram cannot perform prefix.
func RefusingStates(m Match, d *core.Diagram, prefix, events []string) (states, stable, refusing []string) {
	g := graphOf(d)
	reached := g.tauClosure(map[string]bool{d.Init: true})
	for _, event := range prefix {
		next := map[string]bool{}
		for s := range reached {
			for _, e := range g.next(m, s, event) {
				next[e.Dst] = true
			}
		}
		reached = g.tauClosure(next)
	}
	return g.refusingStates(m, reached, events)
}

// refusingStates are states, the stable ones among them and the stable ones
// with no edge for any of events, each sorted.
func (g graph) refusingStates(m Match, states map[string]bool, events []string) (all, stable, refusing []string) {
	all = sorted(states)
	for _, s := range all {
		if len(g.taus(s)) > 0 {
			continue
		}
		stable = append(stable, s)
		if g.refuses(m, s, events) {
			refusing = append(refusing, s)
		}
	}
	return all, stable, refusing
}

// Runs are the paths performing the whole trace, every guard taken as true:
// the tau edges before each event included, none after the last, so that a
// run ends on the edge of the last event. A trace d cannot perform has none.
func Runs(m Match, d *core.Diagram, trace []string) []Path {
	var runs []Path
	walk(m, d, graphOf(d), trace, len(trace), func(_ string, i int, path Path) {
		if i < len(trace) || (len(path) > 0 && path[len(path)-1].Event.Channel == core.Tau) {
			return
		}
		runs = append(runs, slices.Clone(path))
	})
	return runs
}
