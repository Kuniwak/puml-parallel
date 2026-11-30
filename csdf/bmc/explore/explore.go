package explore

import (
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/Kuniwak/puml-parallel/v9/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v9/csdf/glue"
)

// DefaultMaxStates is csdfbmc's bound on the states a walk adds.
const DefaultMaxStates = 100_000

// Options are how a walk goes: MaxStates, positive, bounds the states it
// adds, and Env gives the truth value of each function the checks module's
// ENVIRONMENT declares and gives nothing.
type Options struct {
	MaxStates int
	Env       map[string]bool
}

// Result is what a walk found: the number of states it added, whether the
// bound stopped it adding more, the states with no way out that cannot
// end, the invariants broken at a state, each state at most once per
// invariant, the states with no way out that a value beyond a sample
// gives one, and the steps whose guard held but whose post admitted no
// successor.
type Result struct {
	States       int
	Truncated    bool
	Deadlocks    []Finding
	BoundReached []BoundReached
	Violations   []Violation
	EmptyPosts   int
}

// BoundReached is a state with no way out that a value beyond a sample
// gives one: Witness is the step those values enable, as taken, or "the
// end edge".
type BoundReached struct {
	Witness string
	Finding
}

// Finding is a state the walk found: its control state, the values of its
// variables in declaration order and of the ghosts in order, and the
// events, as taken, from a start state to it as the walk first reached it.
type Finding struct {
	State  string
	Values []*value.Value
	Ghosts []*value.Value
	Trace  []string
}

// Violation is an invariant broken at a state.
type Violation struct {
	Invariant string
	Finding
}

// Run walks the states of m reachable from its start states, breadth first,
// in the order csdfbmc walks them: the edges out of a state in the
// diagram's order, the values of the fields each receives in the order of
// the product of their types, the first field outermost. side is asked
// about the atoms and the checks module, which gave checks. A diagram whose types hold a
// sample, whose bound is told from a deadlock by values beyond it, is
// refused.
func Run(m *Model, checks glue.Checks, side Side, opts Options) (*Result, error) {
	w, err := newWalk(m, checks, side, opts)
	if err != nil {
		return nil, fmt.Errorf("explore.Run: %w", err)
	}
	r, err := w.run()
	if err != nil {
		return nil, fmt.Errorf("explore.Run: %w", err)
	}
	return r, nil
}

type parent struct {
	prev  int // -1 for a start state
	label string
}

type walk struct {
	m       *Model
	side    Side
	checks  glue.Checks
	ev      *evaluator
	max     int
	updated map[string]bool // the events that update a ghost
	env     map[string]bool
	types   typeSet
	wider   *walk // the walk over the values beyond the samples, made at the first state with no way out
	visited *value.Visited
	parents []parent
	result  Result
}

func newWalk(m *Model, checks glue.Checks, side Side, opts Options) (*walk, error) {
	if opts.MaxStates <= 0 {
		return nil, fmt.Errorf("the bound on the states is %d, not positive", opts.MaxStates)
	}
	if err := checkEnvironment(checks.Environment, opts.Env); err != nil {
		return nil, err
	}
	updated := map[string]bool{}
	for _, g := range checks.Ghosts {
		for e := range g.Updates {
			updated[e] = true
		}
	}
	w := &walk{
		m: m, side: side, checks: checks, max: opts.MaxStates, updated: updated, env: opts.Env,
		visited: value.NewVisited(value.NewInterner()),
	}
	w.setTypes(typeSet{types: checks.Types})
	return w, nil
}

// setTypes has the walk range over the values of ts.
func (w *walk) setTypes(ts typeSet) {
	w.types = ts
	w.ev = &evaluator{lits: w.m.lits, atoms: newAsked(w.side, w.checks.Environment, w.env, ts.carrier, w.m.seen), carrier: ts.carrier, familyAt: w.m.familyAt}
}

// UndeclaredError is Options.Env giving functions the checks module's
// ENVIRONMENT does not declare.
type UndeclaredError struct{ Functions []string }

func (e *UndeclaredError) Error() string {
	return fmt.Sprintf("the environment gives %s, which the checks module's ENVIRONMENT does not declare", quoted(e.Functions))
}

// UndecidedError is functions the checks module's ENVIRONMENT declares and
// neither it nor Options.Env gives.
type UndecidedError struct{ Functions []string }

func (e *UndecidedError) Error() string {
	return fmt.Sprintf("nothing decides the environment's functions %s", quoted(e.Functions))
}

func quoted(names []string) string {
	qs := make([]string, len(names))
	for i, n := range names {
		qs[i] = fmt.Sprintf("%q", n)
	}
	return strings.Join(qs, ", ")
}

// checkEnvironment refuses env giving a function ENVIRONMENT does not
// declare, and a declared function nothing gives, naming every one.
func checkEnvironment(declared map[string]glue.Given, env map[string]bool) error {
	var undeclared, undecided []string
	for n := range env {
		if _, ok := declared[n]; !ok {
			undeclared = append(undeclared, n)
		}
	}
	for n, g := range declared {
		if _, ok := env[n]; !ok && g.Truth == nil && !g.Function {
			undecided = append(undecided, n)
		}
	}
	if len(undeclared) > 0 {
		sort.Strings(undeclared)
		return &UndeclaredError{Functions: undeclared}
	}
	if len(undecided) > 0 {
		sort.Strings(undecided)
		return &UndecidedError{Functions: undecided}
	}
	return nil
}

// A state is value.State{the control state as a string, the values of its
// variables in declaration order..., the values of the ghosts...}.

func (w *walk) stateOf(sid string, vars, ghosts []*value.Value) value.State {
	return slices.Concat(value.State{value.String(sid)}, vars, ghosts)
}

func (w *walk) parts(s value.State) (string, []*value.Value, []*value.Value) {
	sid := s[0].Str()
	n := len(w.m.vars[sid])
	return sid, s[1 : 1+n], s[1+n:]
}

func (w *walk) run() (*Result, error) {
	starts, err := w.successorValues(w.m.initPost, map[string]*value.Value{}, w.m.init, "the start edge")
	if err != nil {
		return nil, err
	}
	ghosts := make([]*value.Value, len(w.checks.Ghosts))
	for i, g := range w.checks.Ghosts {
		ghosts[i] = g.Initial
	}
	for _, vars := range starts {
		if err := w.visit(w.stateOf(w.m.init, vars, ghosts), parent{prev: -1}); err != nil {
			return nil, err
		}
	}
	for id := 0; id < w.visited.Len(); id++ {
		s := w.visited.At(id)
		nexts, err := w.transitions(s)
		if err != nil {
			return nil, err
		}
		if len(nexts) == 0 {
			ends, err := w.canEnd(s)
			if err != nil {
				return nil, err
			}
			if !ends {
				witness, err := w.boundWitness(s)
				if err != nil {
					return nil, err
				}
				if witness == "" {
					w.result.Deadlocks = append(w.result.Deadlocks, w.finding(id))
				} else {
					w.result.BoundReached = append(w.result.BoundReached, BoundReached{Witness: witness, Finding: w.finding(id)})
				}
			}
		}
		for _, t := range nexts {
			if _, ok := w.visited.Find(t.state); ok {
				continue
			}
			if w.visited.Len() >= w.max {
				w.result.Truncated = true
				continue
			}
			if err := w.visit(t.state, parent{prev: id, label: t.label}); err != nil {
				return nil, err
			}
		}
	}
	w.result.States = w.visited.Len()
	return &w.result, nil
}

// visit adds s, new to the walk, reached from p, and checks the invariants
// of it.
func (w *walk) visit(s value.State, p parent) error {
	id, added := w.visited.Add(s)
	if !added {
		return nil
	}
	w.parents = append(w.parents, p)
	if len(w.checks.Invariants) == 0 {
		return nil
	}
	sid, vars, ghosts := w.parts(s)
	broken, err := w.side.Invariants([]glue.Binding{w.binding(w.before(sid, vars, nil), ghosts)})
	if err != nil {
		return err
	}
	for _, name := range broken[0] {
		w.result.Violations = append(w.result.Violations, Violation{Invariant: name, Finding: w.finding(id)})
	}
	return nil
}

func (w *walk) finding(id int) Finding {
	sid, vars, ghosts := w.parts(w.visited.At(id))
	var trace []string
	for p := w.parents[id]; p.prev >= 0; p = w.parents[p.prev] {
		trace = append(trace, p.label)
	}
	slices.Reverse(trace)
	return Finding{State: sid, Values: vars, Ghosts: ghosts, Trace: trace}
}

// before is the values a clause reads before a step from the state sid
// holding vars: its variables, and the fields of the event, params.
func (w *walk) before(sid string, vars []*value.Value, params map[string]*value.Value) map[string]*value.Value {
	out := make(map[string]*value.Value, len(vars)+len(params))
	for i, n := range w.m.vars[sid] {
		out[n] = vars[i]
	}
	maps.Copy(out, params)
	return out
}

// binding is what a ghost update or an invariant reads: the ghosts by name
// and before.
func (w *walk) binding(before map[string]*value.Value, ghosts []*value.Value) glue.Binding {
	b := make(glue.Binding, len(before)+len(ghosts))
	for i, g := range w.checks.Ghosts {
		b[g.Name] = ghosts[i]
	}
	for n, v := range before {
		b[n] = visible(v, nil)
	}
	return b
}

type transition struct {
	label string
	state value.State
}

// transitions are the steps out of s, in order.
func (w *walk) transitions(s value.State) ([]transition, error) {
	sid, vars, ghosts := w.parts(s)
	var out []transition
	for _, i := range w.m.out[sid] {
		e := &w.m.edges[i]
		err := w.steps(sid, vars, e, func(before map[string]*value.Value, afters [][]*value.Value) (bool, error) {
			if len(afters) == 0 {
				w.result.EmptyPosts++
				return true, nil
			}
			next, err := w.ghostsAfter(e.channel, before, ghosts)
			if err != nil {
				return false, err
			}
			label := w.label(e, before)
			for _, a := range afters {
				out = append(out, transition{label: label, state: w.stateOf(e.dst, a, next)})
			}
			return true, nil
		})
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

// steps gives yield, for each value of the fields e receives from the
// state sid holding vars whose guard holds, in order, the values before the
// step and those of the variables of e.dst its post allows, until yield
// says to stop.
func (w *walk) steps(sid string, vars []*value.Value, e *edge, yield func(before map[string]*value.Value, afters [][]*value.Value) (bool, error)) error {
	var params []string
	var levels [][]*value.Value
	for _, p := range e.received() {
		vs, err := w.ev.carrier(e.fieldType(p))
		if err != nil {
			return fmt.Errorf("%s: nothing determines the field %s, so it ranges over its type %s: %w", e.describe(), p, e.fieldType(p), err)
		}
		params = append(params, p)
		levels = append(levels, vs)
	}
	for choice := range product(levels) {
		given := make(map[string]*value.Value, len(params))
		for j, p := range params {
			given[p] = choice[j]
		}
		before := w.before(sid, vars, given)
		ok, err := w.ev.holds(e.guard, scope{before: before})
		if err != nil {
			return fmt.Errorf("%s: %w", e.describe(), err)
		}
		if !ok {
			continue
		}
		afters, err := w.successorValues(e.post, before, e.dst, e.describe())
		if err != nil {
			return err
		}
		if more, err := yield(before, afters); err != nil || !more {
			return err
		}
	}
	return nil
}

// enabling is the first step of e from s, as taken; empty when it has
// none.
func (w *walk) enabling(s value.State, e *edge) (string, error) {
	sid, vars, _ := w.parts(s)
	label := ""
	err := w.steps(sid, vars, e, func(before map[string]*value.Value, afters [][]*value.Value) (bool, error) {
		if len(afters) == 0 {
			return true, nil
		}
		label = w.label(e, before)
		return false, nil
	})
	return label, err
}

func (w *walk) ghostsAfter(event string, before map[string]*value.Value, ghosts []*value.Value) ([]*value.Value, error) {
	if !w.updated[event] {
		return ghosts, nil
	}
	got, err := w.side.Ghosts(event, []glue.Binding{w.binding(before, ghosts)})
	if err != nil {
		return nil, err
	}
	return got[0], nil
}

// label is the event of e as taken: each field, in the event's order,
// with the value received or sent, a record's parts in the order its type
// gives them, as csdfbmc builds a record.
func (w *walk) label(e *edge, before map[string]*value.Value) string {
	if len(e.fields) == 0 {
		return e.channel
	}
	parts := make([]string, len(e.fields))
	for i, f := range e.fields {
		d, _ := w.types.domain(e.fieldType(f.Name))
		parts[i] = f.Name + "=" + pythonText(before[f.Name], d, true)
	}
	return e.channel + "(" + strings.Join(parts, ", ") + ")"
}

// pythonText is v as Python's str (top) or repr of it writes it, a record
// of d, a type of records, with its parts in d's order.
func pythonText(v *value.Value, d glue.Domain, top bool) string {
	names, parts, ok := recordParts(d)
	if !ok || v.Kind() != value.KindMap || v.Len() != len(names) {
		if top {
			return value.PythonStr(v)
		}
		return value.PythonRepr(v)
	}
	texts := make([]string, len(names))
	for i, n := range names {
		x, ok := v.Get(value.String(n))
		if !ok {
			return value.PythonRepr(v)
		}
		texts[i] = value.PythonRepr(value.String(n)) + ": " + pythonText(x, parts[n], false)
	}
	return "{" + strings.Join(texts, ", ") + "}"
}

// successorValues are the values of the variables of dst, in declaration
// order, that post allows from before.
func (w *walk) successorValues(post []formula, before map[string]*value.Value, dst, where string) ([][]*value.Value, error) {
	names := w.m.vars[dst]
	afters, err := solve(w.ev, post, names, before, w.m, where)
	if err != nil {
		return nil, err
	}
	out := make([][]*value.Value, len(afters))
	for i, a := range afters {
		vs := make([]*value.Value, len(names))
		for j, n := range names {
			vs[j] = a[n]
		}
		out[i] = vs
	}
	return out, nil
}

// boundWitness is, for the state s with no way out, the first step the
// values beyond the samples enable, as taken, or "the end edge" when they
// enable it: the bound ends s, not the diagram. Empty when they enable
// nothing, and s is a deadlock. No state is added for them.
func (w *walk) boundWitness(s value.State) (string, error) {
	if !w.types.hasSamples() {
		return "", nil
	}
	if w.wider == nil {
		w.wider = &walk{m: w.m, side: w.side, checks: w.checks, max: w.max, updated: w.updated, env: w.env}
		w.wider.setTypes(typeSet{types: w.checks.Types, wide: true})
	}
	ends, err := w.wider.canEnd(s)
	if err != nil || ends {
		return "the end edge", err
	}
	sid, _, _ := w.parts(s)
	for _, i := range w.m.out[sid] {
		label, err := w.wider.enabling(s, &w.m.edges[i])
		if err != nil || label != "" {
			return label, err
		}
	}
	return "", nil
}

func (w *walk) canEnd(s value.State) (bool, error) {
	sid, vars, _ := w.parts(s)
	for _, e := range w.m.ends {
		if e.src != sid {
			continue
		}
		ok, err := w.ev.holds(e.guard, scope{before: w.before(sid, vars, nil)})
		if err != nil || ok {
			return ok, err
		}
	}
	return false, nil
}
