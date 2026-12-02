package explore

import (
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v12/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v12/csdf/glue"
)

// The cone of influence (csdfbmc/cone.py): the state variables whose
// values can decide, along some path, whether a step can be taken, what it
// leads to in them, or what a property says. The variables kept are the
// least set holding every name a guard or an end guard reads, every name an
// invariant or a ghost update reads, every state variable an event sends,
// the map of every family, and every name a conjunct of a post reads
// before the step, except a copy @eq(x', y) of a variable y into a variable
// x' no other conjunct of the post gives a value: y is kept only when x is.

// Reduction is a reduction of the walk that needs to know what the
// properties read.
type Reduction string

const (
	ReductionCone Reduction = "the cone of influence"
	ReductionPOR  Reduction = "partial-order reduction"
)

// UnknownReadsError is a property whose reads cannot be told, an
// invariant or a ghost update that reads any name, which a reduction
// needs to know.
type UnknownReadsError struct {
	Reduction Reduction
	Property  string // the invariant or the ghost update, as a message names it
}

func (e *UnknownReadsError) Error() string {
	return fmt.Sprintf("%s needs to know what %s reads, but it reads any name; name its parameters", e.Reduction, e.Property)
}

// propertyReads are the names the invariants and the ghost updates of
// checks read.
func propertyReads(checks glue.Checks, reduction Reduction) (map[string]bool, error) {
	out := map[string]bool{}
	add := func(property string, names *[]string) error {
		if names == nil {
			return &UnknownReadsError{Reduction: reduction, Property: property}
		}
		for _, n := range *names {
			out[n] = true
		}
		return nil
	}
	for _, inv := range checks.Invariants {
		if err := add(fmt.Sprintf("the invariant %q", inv.Name), inv.Reads); err != nil {
			return nil, err
		}
	}
	for _, g := range checks.Ghosts {
		events := make([]string, 0, len(g.Updates))
		for e := range g.Updates {
			events = append(events, e)
		}
		slices.Sort(events)
		for _, e := range events {
			if err := add(fmt.Sprintf("the update of ghost %q on %s", g.Name, e), g.Updates[e]); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

// LeftOut are the state variables of m outside the cone of influence of
// checks, in the order of the states that hold them and of their
// declarations: those a walk with Options.Cone leaves out. A property
// that reads any name is refused with an UnknownReadsError.
func LeftOut(m *Model, checks glue.Checks) ([]string, error) {
	out, err := leftOut(m, checks)
	if err != nil {
		return nil, fmt.Errorf("explore.LeftOut: %w", err)
	}
	return out, nil
}

// leftOut are the state variables of m outside the cone of influence, in
// the order of the states that hold them and of their declarations.
func leftOut(m *Model, checks glue.Checks) ([]string, error) {
	kept, err := propertyReads(checks, ReductionCone)
	if err != nil {
		return nil, err
	}
	var variables []string
	for _, s := range m.states {
		for _, v := range m.vars[s] {
			if !slices.Contains(variables, v) {
				variables = append(variables, v)
			}
		}
	}
	for x := range m.families {
		kept[x] = true
	}
	for i := range m.edges {
		e := &m.edges[i]
		addAll(kept, namesRead(e.guard, eitherPrimed))
		for _, f := range e.fields {
			if f.Send && slices.Contains(variables, f.Name) {
				kept[f.Name] = true
			}
		}
	}
	for _, x := range m.ends {
		addAll(kept, namesRead(x.guard, eitherPrimed))
	}
	type copying struct{ x, y string }
	var copies []copying
	posts := [][]formula{m.initPost}
	for i := range m.edges {
		posts = append(posts, m.edges[i].post)
	}
	for _, post := range posts {
		writers := map[string]int{}
		for _, c := range post {
			for x := range primedRoots(c) {
				writers[x]++
			}
		}
		for _, c := range post {
			if x, y, ok := copyOf(c); ok && writers[x] == 1 {
				copies = append(copies, copying{x, y})
			} else {
				addAll(kept, namesRead(c, unprimed))
			}
		}
	}
	for grown := true; grown; {
		grown = false
		for _, c := range copies {
			if kept[c.x] && !kept[c.y] {
				kept[c.y] = true
				grown = true
			}
		}
	}
	var out []string
	for _, v := range variables {
		if !kept[v] {
			out = append(out, v)
		}
	}
	return out, nil
}

func addAll(to, from map[string]bool) {
	for n := range from {
		to[n] = true
	}
}

// copyOf is (x, y) when c is the copy @eq(x', y) of a variable into a
// variable, either way round.
func copyOf(c formula) (x, y string, ok bool) {
	b, isBuiltin := c.(builtin)
	if !isBuiltin || b.op != clause.OpEq {
		return "", "", false
	}
	for _, p := range [][2]clause.Term{{b.args[0], b.args[1]}, {b.args[1], b.args[0]}} {
		after, ok1 := p[0].(clause.Free)
		before, ok2 := p[1].(clause.Free)
		if ok1 && ok2 && after.Primed && !before.Primed {
			return after.Name, before.Name, true
		}
	}
	return "", "", false
}

// namesRead are the names of the free variables n holds at any depth
// that mode admits.
func namesRead(n node, mode primeMode) map[string]bool {
	return freeNames(n, mode, nil, nil).names()
}

// primedRoots are the variables n names after the step, by the roots of
// its terms; under ∃ too.
func primedRoots(n node) map[string]bool {
	out := map[string]bool{}
	for _, t := range terms(n) {
		if isPrimed(t) {
			out[clause.Root(t).(clause.Free).Name] = true
		}
	}
	return out
}
