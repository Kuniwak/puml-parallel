package explore

import (
	"slices"

	"github.com/Kuniwak/puml-parallel/v13/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v13/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v13/csdf/core"
	"github.com/Kuniwak/puml-parallel/v13/csdf/glue"
)

// Partial-order reduction (csdfbmc/por.py): at a state, the transitions of
// one instance in place of every enabled one, when that instance moves
// independently of everything else. An edge moves the instance of m at
// its received field p alone when its post writes m and frames every other
// variable of its state, every name its guard and the rest of its post
// read or write is m or a field it receives, and every m they name is
// m[p] or m'[p], the membership of p, or @frame(m', m, p). A map m is
// independent in a control state g when every edge out of g is a self-loop
// and none is tau, every edge out of g that writes m moves an instance of
// m alone and updates no ghost, and no other edge out of g, no invariant
// and no ghost update reads m. The transitions of one instance are taken
// alone when none leads to a state already met or to the state itself.

// partialOrder chooses the ample sets of the states of m. It is made
// whole by newPartialOrder and never changed after, so the expansions of
// states may share it.
type partialOrder struct {
	m           *Model
	reads       map[string]bool                      // what the invariants and the ghost updates read
	updated     map[string]bool                      // the events that update a ghost
	independent map[string]map[string]map[int]string // control state -> independentAt
}

func newPartialOrder(m *Model, checks glue.Checks) (*partialOrder, error) {
	reads, err := propertyReads(checks, ReductionPOR)
	if err != nil {
		return nil, err
	}
	po := &partialOrder{m: m, reads: reads, updated: ghostEvents(checks), independent: map[string]map[string]map[int]string{}}
	for _, g := range m.states {
		po.independent[g] = po.independentOf(g)
	}
	return po, nil
}

// independentAt are the maps whose instances move independently in the
// control state g, each with the edges that move it, by their index, and
// their key field.
func (po *partialOrder) independentAt(g string) map[string]map[int]string {
	return po.independent[g]
}

// independentOf computes independentAt(g).
func (po *partialOrder) independentOf(g string) map[string]map[int]string {
	out := map[string]map[int]string{}
	edges := po.m.out[g]
	for _, i := range edges {
		if e := &po.m.edges[i]; e.dst != g || e.channel == core.Tau {
			return out
		}
	}
	variables := po.m.vars[g]
	writes := map[int]map[string]bool{}
	candidates := map[string]bool{}
	for _, i := range edges {
		writes[i] = written(&po.m.edges[i], variables)
		for x := range writes[i] {
			if !po.reads[x] {
				candidates[x] = true
			}
		}
	}
	for x := range candidates {
		keys := map[int]string{}
		ok := true
		for _, i := range edges {
			e := &po.m.edges[i]
			if writes[i][x] {
				key := ownKey(e, x, variables)
				if key == "" || po.updated[e.channel] {
					ok = false
					break
				}
				keys[i] = key
			} else if readOrWritten(e)[x] {
				ok = false
				break
			}
		}
		if ok {
			out[x] = keys
		}
	}
	return out
}

// ample are the transitions to take from the state s: those of one
// independent instance, or all of them. known says whether a state was met
// already; its error is ample's.
func (po *partialOrder) ample(s value.State, ts []transition, known func(value.State) (bool, error)) ([]transition, error) {
	independent := po.independentAt(s[0].Str())
	if len(independent) == 0 {
		return ts, nil
	}
	type group struct {
		m   string
		key *value.Value
		ts  []transition
	}
	var groups []*group
	for _, t := range ts {
		for x, keys := range independent {
			field, ok := keys[t.edge]
			if !ok {
				continue
			}
			k := t.before[field]
			i := slices.IndexFunc(groups, func(g *group) bool { return g.m == x && value.Equal(g.key, k) })
			if i < 0 {
				groups = append(groups, &group{m: x, key: k})
				i = len(groups) - 1
			}
			groups[i].ts = append(groups[i].ts, t)
		}
	}
	slices.SortStableFunc(groups, func(a, b *group) int { return len(a.ts) - len(b.ts) })
	for _, g := range groups {
		if len(g.ts) == len(ts) {
			break
		}
		met, err := anyMet(g.ts, s, known)
		if err != nil {
			return nil, err
		}
		if met {
			continue
		}
		return g.ts, nil
	}
	return ts, nil
}

// anyMet says whether a transition of ts leads to s or to a state known
// says was met.
func anyMet(ts []transition, s value.State, known func(value.State) (bool, error)) (bool, error) {
	for _, t := range ts {
		if t.state.Equal(s) {
			return true, nil
		}
		ok, err := known(t.state)
		if err != nil || ok {
			return ok, err
		}
	}
	return false, nil
}

// frameOf is x when c is the frame @eq(x', x) of a variable, which keeps
// it.
func frameOf(c formula) (string, bool) {
	x, y, ok := copyOf(c)
	return x, ok && x == y
}

// moving are the conjuncts of e's post but the frames @eq(x', x).
func moving(e *edge) []formula {
	var out []formula
	for _, c := range e.post {
		if _, ok := frameOf(c); !ok {
			out = append(out, c)
		}
	}
	return out
}

// written are the variables of e's destination, variables, its step may
// change: those its post names after the step, but a frame @eq(x', x)
// alone, and those it does not name, which range over their types.
func written(e *edge, variables []string) map[string]bool {
	out := primedRoots(moving(e))
	framed := map[string]bool{}
	for _, c := range e.post {
		if x, ok := frameOf(c); ok {
			framed[x] = true
		}
	}
	for _, v := range variables {
		if !framed[v] {
			out[v] = true
		}
	}
	return out
}

// readOrWritten are the names e's guard and post read or write, but the
// frames.
func readOrWritten(e *edge) map[string]bool {
	out := namesRead(e.guard, eitherPrimed)
	addAll(out, namesRead(moving(e), eitherPrimed))
	return out
}

// ownKey is the received field of e whose instance of m it moves alone,
// every other variable of its destination, variables, framed; empty when
// it moves no instance alone.
func ownKey(e *edge, m string, variables []string) string {
	w := written(e, variables)
	if len(w) != 1 || !w[m] {
		return ""
	}
	received := e.received()
	for n := range readOrWritten(e) {
		if n != m && !slices.Contains(received, n) {
			return ""
		}
	}
	for _, p := range received {
		if onlyAt(e.guard, m, p) && onlyAt(moving(e), m, p) {
			return p
		}
	}
	return ""
}

// onlyAt says whether every m the clause cs names, before or after the
// step, is the entry at p, its membership or its frame at p. Under an ∃
// the index is a bound variable, never the free p.
func onlyAt(cs []formula, m, p string) bool {
	key := clause.Free{Name: p}
	isKey := func(t clause.Term) bool {
		f, ok := t.(clause.Free)
		return ok && f == key
	}
	isMap := func(t clause.Term) (clause.Free, bool) {
		f, ok := t.(clause.Free)
		return f, ok && f.Name == m
	}
	var term func(t clause.Term) bool
	term = func(t clause.Term) bool {
		switch t := t.(type) {
		case clause.Free:
			return t.Name != m
		case clause.Index:
			if _, ok := isMap(t.Map); ok {
				return isKey(t.Key)
			}
			return term(t.Map) && term(t.Key)
		case clause.Field:
			return term(t.Of)
		case clause.App:
			for _, a := range t.Args {
				if !term(a) {
					return false
				}
			}
		}
		return true
	}
	all := func(ts []clause.Term) bool {
		for _, t := range ts {
			if !term(t) {
				return false
			}
		}
		return true
	}
	var conjunct func(c formula) bool
	conjunct = func(c formula) bool {
		switch c := c.(type) {
		case exists:
			for _, b := range c.body {
				if !conjunct(b) {
					return false
				}
			}
			return true
		case builtin:
			a := c.args
			if c.op == clause.OpIn || c.op == clause.OpNotIn {
				if _, ok := isMap(a[1]); ok {
					return isKey(a[0])
				}
			}
			if c.op == clause.OpFrame {
				if f, ok := isMap(a[0]); ok {
					return f.Primed && a[1] == clause.Term(clause.Free{Name: m}) && len(a) == 3 && isKey(a[2])
				}
			}
			return all(a)
		case *atom:
			return all(c.args)
		}
		return true
	}
	for _, c := range cs {
		if !conjunct(c) {
			return false
		}
	}
	return true
}
