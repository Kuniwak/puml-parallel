// Package setfamily computes over families of subsets of a finite universe,
// each subset given by the positions of its elements: their subset-maximal
// and subset-minimal members, and their minimal transversals.
package setfamily

import "slices"

// Set is a subset of a universe: the positions of its elements, ascending.
type Set []int

// Complement is the positions below n that are not in s.
func Complement(s Set, n int) Set {
	c := Set{}
	for i := range n {
		if _, found := slices.BinarySearch(s, i); !found {
			c = append(c, i)
		}
	}
	return c
}

// Transversals are the minimal sets meeting every set of family, sorted, by
// Berge's algorithm: the minimal transversals of the sets so far, each
// extended by an element of the next set it misses, minimized again.
func Transversals(family []Set) []Set {
	tr := []Set{{}}
	for _, s := range family {
		var next []Set
		for _, t := range tr {
			if t.Meets(s) {
				next = append(next, t)
				continue
			}
			for _, i := range s {
				next = append(next, t.With(i))
			}
		}
		tr = Minimal(next)
	}
	return tr
}

// Meets says whether s and t have an element in common.
func (s Set) Meets(t Set) bool {
	return slices.ContainsFunc(s, func(i int) bool { _, found := slices.BinarySearch(t, i); return found })
}

// With is s with i, which it does not hold.
func (s Set) With(i int) Set {
	t := append(slices.Clone(s), i)
	slices.Sort(t)
	return t
}

// SubsetOf says whether every element of s is one of t.
func (s Set) SubsetOf(t Set) bool {
	for _, i := range s {
		if _, found := slices.BinarySearch(t, i); !found {
			return false
		}
	}
	return true
}

// Maximal are the subset-maximal distinct sets of sets, sorted.
func Maximal(sets []Set) []Set {
	return Extremal(sets, func(s, t Set) bool { return len(t) > len(s) && s.SubsetOf(t) })
}

// Minimal are the subset-minimal distinct sets of sets, sorted.
func Minimal(sets []Set) []Set {
	return Extremal(sets, func(s, t Set) bool { return len(t) < len(s) && t.SubsetOf(s) })
}

// Extremal are the distinct sets s of sets for which no set t of them has
// beats(s, t), sorted.
func Extremal(sets []Set, beats func(s, t Set) bool) []Set {
	var out []Set
	for i, s := range sets {
		if !slices.ContainsFunc(sets[:i], func(t Set) bool { return slices.Equal(s, t) }) &&
			!slices.ContainsFunc(sets, func(t Set) bool { return beats(s, t) }) {
			out = append(out, s)
		}
	}
	slices.SortFunc(out, func(a, b Set) int { return slices.Compare(a, b) })
	return out
}

// Named are sets with each position replaced by its element of universe.
func Named(sets []Set, universe []string) [][]string {
	if sets == nil {
		return nil
	}
	out := make([][]string, 0, len(sets))
	for _, s := range sets {
		names := make([]string, 0, len(s))
		for _, i := range s {
			names = append(names, universe[i])
		}
		out = append(out, names)
	}
	return out
}
