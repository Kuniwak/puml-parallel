// Package twin pairs a diagram with another version of it, the same
// diagram but for its clauses: a version in other, or a formal twin whose
// clauses are written in a language.
package twin

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v9/csdf/core"
	"github.com/Kuniwak/puml-parallel/v9/csdf/types"
)

// MismatchError says how the other version, Other, differs from the
// diagram, apart from its clauses.
type MismatchError struct{ Other, Difference string }

func (e MismatchError) Error() string {
	return e.Other + " version is not the same diagram: " + e.Difference
}
func (MismatchError) UserFacing() {}

// Pair is, for each edge of d, the index of the edge of other it is, other
// being another version of d, called name in an error: the same diagram
// but for its clauses, the same states, variables, channels and start
// state, and the same edges and end edges in the same order. It is an
// error naming the first difference otherwise.
func Pair(d, other *core.Diagram, name string) ([]int, error) {
	if err := correspond(d, other, name); err != nil {
		return nil, err
	}
	return pair(d, other, name)
}

// correspond says the first way other differs from d, apart from its
// clauses, or nil when it does not.
func correspond(d, other *core.Diagram, name string) error {
	if !slices.Equal(d.States, other.States) {
		return MismatchError{name, fmt.Sprintf("the states are %s here, %s in %s", strings.Join(d.States, ", "), strings.Join(other.States, ", "), name)}
	}
	for _, st := range d.States {
		if !slices.Equal(d.Vars[st], other.Vars[st]) {
			return MismatchError{name, fmt.Sprintf("the variables of %s are %s here, %s in %s", st, strings.Join(d.Vars[st], ", "), strings.Join(other.Vars[st], ", "), name)}
		}
	}
	if !slices.Equal(channelNames(d), channelNames(other)) {
		return MismatchError{name, fmt.Sprintf("the channels are %s here, %s in %s", strings.Join(channelNames(d), ", "), strings.Join(channelNames(other), ", "), name)}
	}
	for _, ch := range channelNames(d) {
		if typesText(d.Channels[ch]) != typesText(other.Channels[ch]) {
			return MismatchError{name, fmt.Sprintf("the channel %s carries %s here, %s in %s", ch, typesText(d.Channels[ch]), typesText(other.Channels[ch]), name)}
		}
	}
	if d.Init != other.Init {
		return MismatchError{name, fmt.Sprintf("the start state is %s here, %s in %s", d.Init, other.Init, name)}
	}
	if len(d.Edges) != len(other.Edges) {
		return MismatchError{name, fmt.Sprintf("the diagram has %d edges, %s %d", len(d.Edges), name, len(other.Edges))}
	}
	for i := range min(len(d.Ends), len(other.Ends)) {
		if d.Ends[i].Src != other.Ends[i].Src {
			return MismatchError{name, fmt.Sprintf("the %s end edge leaves %s here, %s in %s", ordinal(i+1), d.Ends[i].Src, other.Ends[i].Src, name)}
		}
	}
	if len(d.Ends) != len(other.Ends) {
		return MismatchError{name, fmt.Sprintf("the diagram has %d end edges, %s %d", len(d.Ends), name, len(other.Ends))}
	}
	return nil
}

// pair is, for each edge of d, the index of the edge of other it is: the
// next one of the same shape (edgeShape). Edges of one shape keep their
// order, and the moves of a promotion's edge tell it apart from the edges
// its clauses may reorder it among in an expansion's canonical order.
func pair(d, other *core.Diagram, name string) ([]int, error) {
	waiting := map[string][]int{}
	for j, p := range other.Edges {
		waiting[edgeShape(p)] = append(waiting[edgeShape(p)], j)
	}
	out := make([]int, len(d.Edges))
	for i, e := range d.Edges {
		shape := edgeShape(e)
		if len(waiting[shape]) == 0 {
			return nil, MismatchError{name, fmt.Sprintf("the %s edge goes %s here, and no edge of %s goes so", ordinal(i+1), shape, name)}
		}
		out[i], waiting[shape] = waiting[shape][0], waiting[shape][1:]
	}
	return out, nil
}

// channelNames are the channels of d, sorted.
func channelNames(d *core.Diagram) []string {
	return slices.Sorted(maps.Keys(d.Channels))
}

// typesText is ts as the diagram writes them, separated by commas.
func typesText(ts []types.Type) string {
	words := make([]string, len(ts))
	for i, t := range ts {
		words[i] = t.String()
	}
	return strings.Join(words, ", ")
}

// edgeShape is e without its clauses: for a promotion, with the local
// edges it moves, each as map#index.
func edgeShape(e core.Edge) string {
	shape := fmt.Sprintf("%s --> %s : %s", e.Src, e.Dst, e.Event.Label())
	if len(e.Moves) == 0 {
		return shape
	}
	moves := make([]string, len(e.Moves))
	for i, m := range e.Moves {
		moves[i] = fmt.Sprintf("%s#%d", m.Map, m.Edge)
	}
	return shape + " moving " + strings.Join(moves, ", ")
}

// ordinal is n in English: 1st, 2nd, 3rd, 4th, ...
func ordinal(n int) string {
	suffix := "th"
	switch {
	case n%100 >= 11 && n%100 <= 13:
	case n%10 == 1:
		suffix = "st"
	case n%10 == 2:
		suffix = "nd"
	case n%10 == 3:
		suffix = "rd"
	}
	return fmt.Sprintf("%d%s", n, suffix)
}
