package cover

import "sort"

// Ratio is how many items of a criterion are covered out of how many.
type Ratio struct {
	Criterion string
	Covered   int
	Total     int
}

// Coverage counts, per criterion in name order, the items the choices
// covered out of the universe: the items given and the items of the rows.
func Coverage(universe []Key, rows []Row, chosen []Choice) []Ratio {
	all := map[Key]bool{}
	for _, k := range universe {
		all[k] = true
	}
	for _, r := range rows {
		all[Key{r.Criterion, r.Item}] = true
	}
	covered := map[Key]bool{}
	for _, c := range chosen {
		for _, k := range c.New {
			covered[k] = true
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
