// Package refusals computes, with every guard of a Composable State Diagram
// taken as true, the refusals it may make after a trace: the maximal ones,
// which are failures of its structure, and the minimal sets it cannot refuse,
// which are non-failures whatever its clauses.
package refusals

import (
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/setfamily"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
)

// StableStates are the states with no tau edge among those d may be in after
// trace, tau edges followed after each event and after the last, the events
// performed by the edges whose events they are (tracechk.Matches); sorted.
// A trace no run performs, which a false guard cannot change, is refused.
func StableStates(d *core.Diagram, trace []string) ([]string, error) {
	states, err := tracechk.StatesAfter(d, trace)
	if err != nil {
		return nil, err
	}
	g := tracechk.GraphOf(d)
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
// of the elements of alphabet each state has no edge for (tracechk.Matches): each in
// the order of alphabet, sorted by the positions of their elements in it. A
// state that accepts the whole alphabet has the empty refusal, maximal only
// when every state does; with no state there is none.
func MaximalRefusals(d *core.Diagram, states []string, alphabet []string) [][]string {
	return setfamily.Named(setfamily.Maximal(refusalsOf(d, states, alphabet)), alphabet)
}

// MinimalNonRefusals are the minimal sets of elements of alphabet that meet
// what each of states accepts, the elements it has an edge for
// (tracechk.Matches):
// none of states refuses them, so no stable state among them does. Each is
// in the order of alphabet, and they are sorted as MaximalRefusals sorts
// refusals. A state accepting nothing leaves none; with no state the empty
// set is the only one. Their number may be exponential in the states.
func MinimalNonRefusals(d *core.Diagram, states []string, alphabet []string) [][]string {
	var accepted []setfamily.Set
	for _, r := range refusalsOf(d, states, alphabet) {
		accepted = append(accepted, setfamily.Complement(r, len(alphabet)))
	}
	return setfamily.Named(setfamily.Transversals(accepted), alphabet)
}

// refusalsOf are the refusals of states, in order: of each, the elements of
// alphabet it has no edge for (tracechk.Matches).
func refusalsOf(d *core.Diagram, states []string, alphabet []string) []setfamily.Set {
	g := tracechk.GraphOf(d)
	var sets []setfamily.Set
	for _, s := range states {
		r := setfamily.Set{}
		for i, a := range alphabet {
			if g.Refuses(s, []string{a}) {
				r = append(r, i)
			}
		}
		sets = append(sets, r)
	}
	return sets
}
