package explore

import (
	"fmt"
	"maps"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gosymmetry"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
)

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
// may hold an ID besides the params and the maps (protocol.Holding).
type Holding[A comparable] = protocol.Holding[A]

// EnvironmentTellsApart is how the function of the environment fn, given
// in the checks module by a body the glue reads, tells apart two IDs of a
// group of groups, its arguments holding what kinds says and fields the
// fields that may hold one, or "" when it does not; read is false when
// the glue has no body of fn to read, and the walk tries its values
// instead.
type EnvironmentTellsApart func(fn string, kinds []Kind, fields, scalarFields []string, groups [][]string) (why string, read bool, err error)

// Kind is what an argument may hold an ID as (gosymmetry.Kind).
type Kind = gosymmetry.Kind

// NoCodeTellsApart is the ModuleTellsApart of checks naming no function:
// no code of them reads an ID, so nothing is asked (docs/GLUE_PROTOCOL.md,
// Checks data and checks code).
func NoCodeTellsApart([]string, []string, Holding[string], [][]string) (string, error) {
	return "", nil
}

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

// walk is what takes the steps of the states of m: the values of the
// fields of an edge, its guard and the values after it, as csdfirbmc next
// gives them (Initial, Next).
type walk struct {
	m       *Model
	side    Side
	checks  protocol.Checks
	ev      *evaluator
	types   typeSet
	planner *planner
}

// newWalk is the walk of m, the atoms and the checks module, which gave
// checks, answered by side, refusing what csdfirbmc refuses before it
// walks.
func newWalk(m *Model, checks protocol.Checks, side Side) (*walk, error) {
	if err := m.checkFields(); err != nil {
		return nil, err
	}
	// An any_value is read as an ∃, so checkAnyValue says first what an any_value over the
	// type any is.
	ts := typeSet{types: checks.Types}
	if err := m.checkAnyValue(ts); err != nil {
		return nil, err
	}
	if err := m.checkExists(); err != nil {
		return nil, err
	}
	ev := &evaluator{lits: m.lits, atoms: newAsked(side, checks.Environment, ts.carrier, m.seen), carrier: ts.carrier, familyAt: m.familyAt, obs: noObserver{}}
	w := &walk{m: m, side: side, checks: checks, types: ts, ev: ev, planner: newPlanner(m, ts, ev)}
	if err := w.checkLiterals(); err != nil {
		return nil, err
	}
	if err := checkEnvironment(checks.Environment); err != nil {
		return nil, err
	}
	return w, nil
}

// ghostEvents are the events on which checks updates a ghost.
func ghostEvents(checks protocol.Checks) map[string]bool {
	out := map[string]bool{}
	for _, g := range checks.Ghosts {
		for e := range g.Updates {
			out[e] = true
		}
	}
	return out
}

// UndecidedError is functions the checks module's ENVIRONMENT declares and
// gives nothing.
type UndecidedError = model.UndecidedError

// checkEnvironment refuses a declared function nothing gives, naming
// every one.
func checkEnvironment(declared map[string]protocol.Given) error {
	if _, left := environmentOf(declared); len(left) > 0 {
		return &UndecidedError{Functions: left}
	}
	return nil
}

// environmentOf are the functions declared declares and those of them it
// gives nothing, each sorted.
func environmentOf(declared map[string]protocol.Given) (names, left []string) {
	for _, n := range slices.Sorted(maps.Keys(declared)) {
		names = append(names, n)
		if g := declared[n]; g.Truth == nil && !g.Function {
			left = append(left, n)
		}
	}
	return names, left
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

// successorValues are the values of the variables of dst, in declaration
// order, that post allows from before.
func (w *walk) successorValues(post []formula, before map[string]*value.Value, dst, where string) ([][]*value.Value, error) {
	names := w.m.vars[dst]
	afters, err := solve(w.ev, post, names, before, w.m, nil, where)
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
