package cover

import "sort"

// Ratio is how many items of a criterion are covered out of how many.
type Ratio struct {
	Criterion string
	Covered   int
	Total     int
}

// Coverage counts, per criterion in name order, the items the choices
// covered against the universe; an item covered but not in the universe is
// counted in it.
func Coverage(universe []Key, chosen []Choice) []Ratio {
	all := map[Key]bool{}
	for _, k := range universe {
		all[k] = true
	}
	covered := map[Key]bool{}
	for _, c := range chosen {
		for _, k := range c.New {
			covered[k] = true
			all[k] = true
		}
	}
	by := map[string]*Ratio{}
	for k := range all {
		r := by[k.Criterion]
		if r == nil {
			r = &Ratio{Criterion: k.Criterion}
			by[k.Criterion] = r
		}
		r.Total++
		if covered[k] {
			r.Covered++
		}
	}
	out := make([]Ratio, 0, len(by))
	for _, r := range by {
		out = append(out, *r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Criterion < out[j].Criterion })
	return out
}
