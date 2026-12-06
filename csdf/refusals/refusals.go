// Package refusals computes, with every guard of a Composable State Diagram
// taken as true, the refusals it may make after a trace: the maximal ones,
// which are failures of its structure, and the minimal sets it cannot refuse,
// which are non-failures whatever its clauses.
package refusals

import (
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
)

// StableStates are the states with no tau edge among those d may be in after
// trace, tau edges followed after each event and after the last, the events
// performed by the edges m matches them with; sorted. A trace no run
// performs, which a false guard cannot change, is refused.
func StableStates(m tracechk.Match, d *core.Diagram, trace []string) ([]string, error) {
	g := tracechk.GraphOf(d)
	states := g.TauClosure(map[string]bool{d.Init: true})
	for i, event := range trace {
		states = g.After(m, states, event)
		if len(states) == 0 {
			return nil, fmt.Errorf("not a trace even with every guard true: no state the diagram may be in after %d events has an edge for %q", i, event)
		}
	}
	var stable []string
	for s := range states {
		if g.Stable(s) {
			stable = append(stable, s)
		}
	}
	slices.Sort(stable)
	return stable, nil
}

// MaximalRefusals are the subset-maximal distinct refusals of states, those
// of the elements of alphabet each state has no edge m matches with: each in
// the order of alphabet, sorted by the positions of their elements in it. A
// state that accepts the whole alphabet has the empty refusal, maximal only
// when every state does; with no state there is none.
func MaximalRefusals(m tracechk.Match, d *core.Diagram, states []string, alphabet []string) [][]string {
	return named(maximal(refusalsOf(m, d, states, alphabet)), alphabet)
}


// refusalsOf are the refusals of states, in order: of each, the elements of
// alphabet it has no edge m matches with.
func refusalsOf(m tracechk.Match, d *core.Diagram, states []string, alphabet []string) []set {
	g := tracechk.GraphOf(d)
	var sets []set
	for _, s := range states {
		r := set{}
		for i, a := range alphabet {
			if g.Refuses(m, s, []string{a}) {
				r = append(r, i)
			}
		}
		sets = append(sets, r)
	}
	return sets
}


// set is a subset of an alphabet: the positions of its elements, ascending.
type set []int

// subsetOf says whether every element of s is one of t.
func (s set) subsetOf(t set) bool {
	for _, i := range s {
		if _, found := slices.BinarySearch(t, i); !found {
			return false
		}
	}
	return true
}

// maximal are the subset-maximal distinct sets of sets, sorted.
func maximal(sets []set) []set {
	return extremal(sets, func(s, t set) bool { return len(t) > len(s) && s.subsetOf(t) })
}


// extremal are the distinct sets s of sets for which no set t of them has
// beats(s, t), sorted.
func extremal(sets []set, beats func(s, t set) bool) []set {
	var out []set
	for i, s := range sets {
		if !slices.ContainsFunc(sets[:i], func(t set) bool { return slices.Equal(s, t) }) &&
			!slices.ContainsFunc(sets, func(t set) bool { return beats(s, t) }) {
			out = append(out, s)
		}
	}
	slices.SortFunc(out, func(a, b set) int { return slices.Compare(a, b) })
	return out
}

// named are sets with each position replaced by its element of alphabet.
func named(sets []set, alphabet []string) [][]string {
	if sets == nil {
		return nil
	}
	out := make([][]string, 0, len(sets))
	for _, s := range sets {
		names := make([]string, 0, len(s))
		for _, i := range s {
			names = append(names, alphabet[i])
		}
		out = append(out, names)
	}
	return out
}
