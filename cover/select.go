// Package cover selects, within a budget, the candidates that cover the most
// weight of coverage items: a greedy weighted set cover.
package cover

import (
	"fmt"
	"sort"
)

// Key names a coverage item: the criterion it belongs to and the item.
type Key struct {
	Criterion string
	Item      string
}

// Row says that a candidate covers an item.
type Row struct {
	Candidate string
	Criterion string
	Item      string
	// Weight, when given, is the item's weight, over the criterion's.
	Weight *float64
}

// Weights gives the weight of an item of each criterion; a criterion it
// does not name weighs 1.
type Weights map[string]float64

func (w Weights) of(k Key) float64 {
	if v, ok := w[k.Criterion]; ok {
		return v
	}
	return 1
}

// Choice is a selected candidate, the weight it added and the items it
// covered first, in order.
type Choice struct {
	Candidate string
	Gain      float64
	New       []Key
}

// Select picks candidates one at a time, each covering the most weight not
// yet covered, ties broken by the candidate's name, until no candidate adds
// weight or budget candidates are picked; a budget of 0 is no limit.
//
// Rows giving one item different weights are an error.
func Select(rows []Row, weights Weights, budget int) ([]Choice, error) {
	items := map[string]map[Key]bool{}
	own := map[Key]float64{}
	for _, r := range rows {
		if r.Weight != nil {
			k := Key{r.Criterion, r.Item}
			if w, ok := own[k]; ok && w != *r.Weight {
				return nil, fmt.Errorf("cover.Select: item %s %q weighs both %g and %g", r.Criterion, r.Item, w, *r.Weight)
			}
			own[k] = *r.Weight
		}
		if items[r.Candidate] == nil {
			items[r.Candidate] = map[Key]bool{}
		}
		items[r.Candidate][Key{r.Criterion, r.Item}] = true
	}
	names := make([]string, 0, len(items))
	for n := range items {
		names = append(names, n)
	}
	sort.Strings(names)

	covered := map[Key]bool{}
	var chosen []Choice
	for budget == 0 || len(chosen) < budget {
		best, bestGain := "", 0.0
		for _, n := range names {
			if g := gain(items[n], covered, weights, own); g > bestGain {
				best, bestGain = n, g
			}
		}
		if best == "" {
			break
		}
		var fresh []Key
		for k := range items[best] {
			if !covered[k] {
				fresh = append(fresh, k)
				covered[k] = true
			}
		}
		sort.Slice(fresh, func(i, j int) bool {
			if fresh[i].Criterion != fresh[j].Criterion {
				return fresh[i].Criterion < fresh[j].Criterion
			}
			return fresh[i].Item < fresh[j].Item
		})
		chosen = append(chosen, Choice{Candidate: best, Gain: bestGain, New: fresh})
	}
	return chosen, nil
}

func gain(items, covered map[Key]bool, weights Weights, own map[Key]float64) float64 {
	g := 0.0
	for k := range items {
		if covered[k] {
			continue
		}
		if w, ok := own[k]; ok {
			g += w
		} else {
			g += weights.of(k)
		}
	}
	return g
}

// UnusedCriteria names, in order, the criteria weights gives a weight but no
// row has.
func UnusedCriteria(weights Weights, rows []Row) []string {
	seen := map[string]bool{}
	for _, r := range rows {
		seen[r.Criterion] = true
	}
	var out []string
	for c := range weights {
		if !seen[c] {
			out = append(out, c)
		}
	}
	sort.Strings(out)
	return out
}
