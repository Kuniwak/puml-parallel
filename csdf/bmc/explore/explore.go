package explore

import (
	"fmt"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gosymmetry"
	"slices"
	"sort"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

// DefaultMaxStates is csdfirbmc's bound on the states a walk adds.
const DefaultMaxStates = 100_000

// Options are how a walk goes: MaxStates, positive, bounds the states it
// adds; Env gives the truth value of each function the checks module's
// ENVIRONMENT declares and gives nothing; Cone leaves out the variables
// outside the cone of influence, each kept at value.LeftOut; POR takes,
// at a state, the transitions of one instance that moves independently
// alone (partial-order reduction); Symmetry stores a state by one
// renaming of the IDs of the types the checks module declares SYMMETRIC
// (symmetry reduction), asking it what only the glue's language answers,
// and still expands and reports the state as met; nil walks without it;
// Stats counts what each edge took (EdgeStats).
type Options struct {
	MaxStates int
	Env       map[string]bool
	Cone      bool
	POR       bool
	Symmetry  *Symmetry
	Stats     bool
}

// TellsApart is how atom tells apart two IDs of a group of groups, which
// its arguments params range over and its arguments maps are keyed by, h
// saying more of what may hold one, or "" when it does not: the evaluator
// protocol's symmetric request.
type TellsApart func(atom clause.AtomWire, params, maps []int, h Holding[int], groups [][]string) (string, error)

// ModuleTellsApart is how the checks module tells apart two IDs of a group
// of groups, which names range over and maps are keyed by, h saying more
// of what may hold one, or "" when it does not: the evaluator protocol's
// module_symmetric request.
type ModuleTellsApart func(names, maps []string, h Holding[string], groups [][]string) (string, error)

// Holding is what the symmetric and module_symmetric requests say of what
// may hold an ID besides the params and the maps (glue.Holding).
type Holding[A comparable] = glue.Holding[A]

// EnvironmentTellsApart is how the function of the environment fn, given
// in the checks module by a body the glue reads, tells apart two IDs of a
// group of groups, its arguments holding what kinds says and fields the
// fields that may hold one, or "" when it does not; read is false when
// the glue has no body of fn to read, and the walk tries its values
// instead.
type EnvironmentTellsApart func(fn string, kinds []Kind, fields, scalarFields []string, groups [][]string) (why string, read bool, err error)

// Kind is what an argument may hold an ID as (gosymmetry.Kind).
type Kind = gosymmetry.Kind

// ReadsNoBody is the EnvironmentTellsApart of a glue that reads no body
// of a function of the environment: every one is tried on its values.
func ReadsNoBody(string, []Kind, []string, []string, [][]string) (why string, read bool, err error) {
	return "", false, nil
}

// Symmetry is what symmetry reduction asks of the glue's language; a glue
// that reads no body of a function of the environment gives ReadsNoBody.
type Symmetry struct {
	TellsApart            TellsApart
	ModuleTellsApart      ModuleTellsApart
	EnvironmentTellsApart EnvironmentTellsApart
}

// Result is what a walk found: the number of states it added, whether the
// bound stopped it adding more, the states with no way out that cannot
// end, the invariants broken at a state, each state at most once per
// invariant, the states with no way out that a value beyond a sample
// gives one, and the steps whose guard held but whose post admitted no
// successor; the variables the cone of influence left out, in order;
// and, with Options.Stats, what each edge took, the most valuations
// checked first, then in the diagram's order.
type Result struct {
	States       int
	Truncated    bool
	Deadlocks    []Finding
	BoundReached []BoundReached
	Violations   []Violation
	EmptyPosts   int
	LeftOut      []string
	Stats        []EdgeStats
}

// EdgeStats is what the walk took at an edge (csdfbmc/explore.py,
// EdgeStats): Edge names it and Index is its place among the diagram's
// edges, from 0, which tells apart edges named alike; Tried, the values of its fields in the full product the
// walk ranges over; Pruned, those of them dropped without being offered;
// GuardEvaluated, the conjuncts of its guard evaluated, each up to the
// first false; PrunedBy, how many of Pruned each kind of pruning step
// dropped, by its kind (PrunedEdge, PrunedDrawn, or the kind of the
// conjunct that rejected them, conjunctKind), only kinds that dropped some;
// GuardHeld, the values the whole guard held of; Checked, the
// valuations after the step checked against its post; Successors, the
// successors they gave; Ranged, what nothing determined, which ranged
// over its type, a field as ?name and a value after the step as name',
// in order.
type EdgeStats struct {
	Edge           string
	Index          int
	Tried          int
	Pruned         int
	PrunedBy       map[string]int
	GuardEvaluated int
	GuardHeld      int
	Checked        int
	Successors     int
	Ranged         []string
}

// The kinds of pruning step EdgeStats.PrunedBy counts besides the kinds
// of conjuncts: PrunedEdge, an edge dropped as a whole, before its fields
// range, by a test of the state no value of them passes (planner.dead);
// PrunedDrawn, the values a level drawn from the keys or entries of a map
// leaves out; the valuations of an input function leave out none of what
// tried counts.
const (
	PrunedEdge  = "edge"
	PrunedDrawn = "drawn"
)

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
// in the order csdfirbmc walks them: the edges out of a state in the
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
	leftOut map[string]bool // the variables the cone of influence leaves out
	por     *partialOrder   // nil without partial-order reduction
	kept    representatives // what a state is stored by
	wider   *walk           // the walk over the values beyond the samples, made at the first state with no way out
	planner *planner
	visited *value.Visited
	parents []parent
	result  Result
}

func newWalk(m *Model, checks glue.Checks, side Side, opts Options) (*walk, error) {
	if opts.MaxStates <= 0 {
		return nil, fmt.Errorf("the bound on the states is %d, not positive", opts.MaxStates)
	}
	return newUnbounded(m, checks, side, opts)
}

// newUnbounded is the walk of m newWalk makes, its bound, opts.MaxStates,
// unchecked: for what asks of the steps of a state and adds no state.
func newUnbounded(m *Model, checks glue.Checks, side Side, opts Options) (*walk, error) {
	if err := m.checkFields(); err != nil {
		return nil, err
	}
	if err := m.checkExists(); err != nil {
		return nil, err
	}
	var left []string
	if opts.Cone {
		var err error
		if left, err = leftOut(m, checks); err != nil {
			return nil, err
		}
	}
	w := walkOver(m, checks, side, opts, typeSet{types: checks.Types}, setOf(left))
	w.result.LeftOut = left
	if opts.Stats {
		w.ev.obs = newCounter()
	}
	if err := w.checkLiterals(); err != nil {
		return nil, err
	}
	if err := checkEnvironment(checks.Environment, opts.Env); err != nil {
		return nil, err
	}
	if opts.POR {
		po, err := newPartialOrder(m, checks)
		if err != nil {
			return nil, err
		}
		w.por = po
	}
	if opts.Symmetry != nil {
		sy, err := newSymmetry(m, checks, side, *opts.Symmetry, w.types, opts.Env)
		if err != nil {
			return nil, err
		}
		w.kept = &renamed{sy: sy}
	}
	return w, nil
}

// walkOver is the walk of m over the values of ts, unchecked, keeping the
// variables of leftOut at value.LeftOut.
func walkOver(m *Model, checks glue.Checks, side Side, opts Options, ts typeSet, leftOut map[string]bool) *walk {
	updated := ghostEvents(checks)
	ev := &evaluator{lits: m.lits, atoms: newAsked(side, checks.Environment, opts.Env, ts.carrier, m.seen), carrier: ts.carrier, familyAt: m.familyAt, obs: noObserver{}}
	return &walk{
		m: m, side: side, checks: checks, max: opts.MaxStates, updated: updated, env: opts.Env, types: ts, ev: ev,
		planner: newPlanner(m, ts, ev), visited: value.NewVisited(value.NewInterner()), leftOut: leftOut, kept: asTheyAre{},
	}
}

func setOf(names []string) map[string]bool {
	out := make(map[string]bool, len(names))
	for _, n := range names {
		out[n] = true
	}
	return out
}

// ghostEvents are the events on which checks updates a ghost.
func ghostEvents(checks glue.Checks) map[string]bool {
	out := map[string]bool{}
	for _, g := range checks.Ghosts {
		for e := range g.Updates {
			out[e] = true
		}
	}
	return out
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
		s := w.state(id)
		nexts, err := w.transitions(s)
		if err != nil {
			return nil, err
		}
		if w.por != nil {
			if nexts, err = w.por.ample(s, nexts, w.met); err != nil {
				return nil, err
			}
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
			key, err := w.key(t.state)
			if err != nil {
				return nil, err
			}
			if _, ok := w.visited.Find(key); ok {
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
	stats, err := w.ev.obs.stats(w.m)
	if err != nil {
		return nil, err
	}
	w.result.Stats = stats
	return &w.result, nil
}

// met says whether the walk met s already: the cycle proviso of
// partial-order reduction asks it, and it must answer for the whole walk,
// every state any expansion added, even when the states met are kept in
// shards.
func (w *walk) met(s value.State) (bool, error) {
	key, err := w.key(s)
	if err != nil {
		return false, err
	}
	_, ok := w.visited.Find(key)
	return ok, nil
}

// key is what the walk stores s by.
func (w *walk) key(s value.State) (value.State, error) { return w.kept.key(w, s) }

// state is the state numbered id, as the walk met it.
func (w *walk) state(id int) value.State { return w.kept.met(w, id) }

// representatives are what the walk stores a state by, and how it gives
// back the state as it met it.
type representatives interface {
	key(w *walk, s value.State) (value.State, error)
	added(s value.State)
	met(w *walk, id int) value.State
}

// asTheyAre stores each state as it is: the walk without symmetry
// reduction.
type asTheyAre struct{}

func (asTheyAre) key(_ *walk, s value.State) (value.State, error) { return s, nil }
func (asTheyAre) added(value.State)                               {}
func (asTheyAre) met(w *walk, id int) value.State                 { return w.visited.At(id) }

// renamed stores each state by the representative of its renamings
// (symmetry reduction), keeping each state as the walk met it.
type renamed struct {
	sy    *symmetry
	asMet []value.State // by number
}

func (r *renamed) key(w *walk, s value.State) (value.State, error) {
	sid, vars, ghosts := w.parts(s)
	least, err := r.sy.canonical(sid, vars, ghosts)
	if err != nil {
		return nil, err
	}
	return w.stateOf(sid, least, ghosts), nil
}

func (r *renamed) added(s value.State)             { r.asMet = append(r.asMet, s) }
func (r *renamed) met(_ *walk, id int) value.State { return r.asMet[id] }

// visit adds s, new to the walk, reached from p, and checks the invariants
// of it.
func (w *walk) visit(s value.State, p parent) error {
	key, err := w.key(s)
	if err != nil {
		return err
	}
	id, added := w.visited.Add(key)
	if !added {
		return nil
	}
	w.kept.added(s)
	w.parents = append(w.parents, p)
	if len(w.checks.Invariants) == 0 {
		return nil
	}
	sid, vars, ghosts := w.parts(s)
	broken, err := w.side.Invariants([]glue.Binding{w.binding(w.before(sid, vars, nil), ghosts)})
	if err != nil {
		return fmt.Errorf("the state %s: %w", sid, err)
	}
	for _, name := range broken[0] {
		w.result.Violations = append(w.result.Violations, Violation{Invariant: name, Finding: w.finding(id)})
	}
	return nil
}

func (w *walk) finding(id int) Finding {
	sid, vars, ghosts := w.parts(w.state(id))
	var trace []string
	for p := w.parents[id]; p.prev >= 0; p = w.parents[p.prev] {
		trace = append(trace, p.label)
	}
	slices.Reverse(trace)
	return Finding{State: sid, Values: vars, Ghosts: ghosts, Trace: trace}
}

func (w *walk) before(sid string, vars []*value.Value, params map[string]*value.Value) map[string]*value.Value {
	return w.m.before(sid, vars, params)
}

// binding is what a ghost update or an invariant reads: the ghosts by name
// and before, but the variables left out, which none reads.
func (w *walk) binding(before map[string]*value.Value, ghosts []*value.Value) glue.Binding {
	b := make(glue.Binding, len(before)+len(ghosts))
	for i, g := range w.checks.Ghosts {
		b[g.Name] = ghosts[i]
	}
	for n, v := range before {
		if v.Kind() != value.KindLeftOut {
			b[n] = visible(v, nil)
		}
	}
	return b
}

// transition is a step: its event as taken, the state it leads to, the
// index of its edge and the values before it, the fields of its event
// among them.
type transition struct {
	label  string
	state  value.State
	edge   int
	before map[string]*value.Value
}

// transitions are the steps out of s, in order.
func (w *walk) transitions(s value.State) ([]transition, error) {
	sid, vars, ghosts := w.parts(s)
	var out []transition
	for _, i := range w.m.out[sid] {
		e := &w.m.edges[i]
		w.ev.obs.enter(i)
		err := w.steps(sid, vars, e, func(before map[string]*value.Value, afters [][]*value.Value) (bool, error) {
			if len(afters) == 0 {
				w.result.EmptyPosts++
				return true, nil
			}
			next, err := w.ghostsAfter(e.channel, before, ghosts)
			if err != nil {
				return false, fmt.Errorf("%s: %w", e.describe(), err)
			}
			label := w.label(e, before)
			for _, a := range afters {
				out = append(out, transition{label: label, state: w.stateOf(e.dst, a, next), edge: i, before: before})
			}
			return true, nil
		})
		w.ev.obs.leave()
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
	p, err := w.planner.planOf(sid, e)
	if err != nil {
		return err
	}
	obs := w.ev.obs
	for _, r := range p.ranged {
		obs.ranged(r)
	}
	valuations, err := w.planner.offers(sid, vars, e, p, func(before map[string]*value.Value) (bool, error) {
		obs.offered()
		ok, err := w.ev.holds(p.rest, scope{before: before})
		if err != nil {
			return false, fmt.Errorf("%s: %w", e.describe(), err)
		}
		if !ok {
			return true, nil
		}
		afters, err := w.successorValues(e.post, before, e.dst, e.describe())
		if err != nil {
			return false, err
		}
		obs.held(len(afters))
		return yield(before, afters)
	})
	obs.tried(p.size() * valuations)
	return err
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
	if err != nil {
		return "", err
	}
	return label, nil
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
// with the value received or sent, as csdfirbmc writes it.
func (w *walk) label(e *edge, before map[string]*value.Value) string {
	if len(e.fields) == 0 {
		return e.channel
	}
	parts := make([]string, len(e.fields))
	for i, f := range e.fields {
		parts[i] = f.Name + "=" + value.PythonStr(before[f.Name])
	}
	return e.channel + "(" + strings.Join(parts, ", ") + ")"
}

// successorValues are the values of the variables of dst, in declaration
// order, that post allows from before, each variable left out at
// value.LeftOut, each once.
func (w *walk) successorValues(post []formula, before map[string]*value.Value, dst, where string) ([][]*value.Value, error) {
	names := w.m.vars[dst]
	afters, err := solve(w.ev, post, names, before, w.m, w.leftOut, where)
	if err != nil {
		return nil, err
	}
	out := make([][]*value.Value, 0, len(afters))
	seen := map[uint64][]value.State{}
	for _, a := range afters {
		vs := make(value.State, len(names))
		for j, n := range names {
			if w.leftOut[n] {
				vs[j] = value.LeftOut
			} else {
				vs[j] = a[n]
			}
		}
		if len(w.leftOut) > 0 {
			h := vs.Hash()
			if slices.ContainsFunc(seen[h], vs.Equal) {
				continue
			}
			seen[h] = append(seen[h], vs)
		}
		out = append(out, vs)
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
		w.wider = walkOver(w.m, w.checks, w.side, Options{MaxStates: w.max, Env: w.env}, typeSet{types: w.checks.Types, wide: true}, w.leftOut)
	}
	ends, err := w.wider.canEnd(s)
	if err != nil {
		return "", err
	}
	if ends {
		return "the end edge", nil
	}
	sid, _, _ := w.parts(s)
	for _, i := range w.m.out[sid] {
		label, err := w.wider.enabling(s, &w.m.edges[i])
		if err != nil {
			return "", err
		}
		if label != "" {
			return label, nil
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
