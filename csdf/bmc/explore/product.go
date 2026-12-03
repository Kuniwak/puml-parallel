package explore

import (
	"iter"
	"maps"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// product is every choice of one value of each of levels, the first level
// outermost, as itertools.product gives them; the slice it yields is
// reused, so a caller keeping a choice clones it.
func product(levels [][]*value.Value) iter.Seq[[]*value.Value] {
	return func(yield func([]*value.Value) bool) {
		for _, l := range levels {
			if len(l) == 0 {
				return
			}
		}
		at := make([]int, len(levels))
		choice := make([]*value.Value, len(levels))
		for {
			for i, j := range at {
				choice[i] = levels[i][j]
			}
			if !yield(choice) {
				return
			}
			i := len(levels) - 1
			for ; i >= 0; i-- {
				at[i]++
				if at[i] < len(levels[i]) {
					break
				}
				at[i] = 0
			}
			if i < 0 {
				return
			}
		}
	}
}

// levelFn gives the values of a level after the prefix so far, or what
// stops the product; it does not keep the prefix, which the product
// reuses. A level an input function gives asks it only when the product
// reaches the level, so an edge dropped before its product starts asks
// none.
type levelFn func(prefix []*value.Value) ([]*value.Value, error)

// stepFn is a step of the prefixes of one length: given the prefix and
// given, a copy of what the steps of the shorter prefixes bound, it
// returns given, with what it binds added, or nil when it rejects the
// prefix, with the kind of what rejected it (conjunctKind). It must not
// keep the prefix or given once it returns: the product reuses both.
type stepFn func(prefix []*value.Value, given map[string]*value.Value) (binds map[string]*value.Value, rejectedBy string, err error)

// prunedProduct gives yield the tuples of the product levels give, in
// order, each with what the steps bound of it, until yield says to stop
// (csdfbmc/product.py, pruned_product). steps[d], when not nil, is asked of
// the prefixes of length d, once, at the first complete tuple below it,
// the shallowest first, and never of a prefix no complete tuple extends;
// nothing below a prefix it rejects is enumerated further, and rejected,
// when not nil, is told it and the kind the step gave, once
// (csdfbmc/product.py, on_prune); kept, when not nil, is told the values
// a level gave after a prefix once every tuple below it was enumerated,
// when no step rejected it or a shorter one (csdfbmc/product.py, on_level).
// The prefix yield, rejected and kept are given is reused after they
// return; the map, nil when no step bound anything, is yield's own.
func prunedProduct(levels []levelFn, steps []stepFn, rejected func(prefix []*value.Value, kind string), kept func(prefix, values []*value.Value), yield func(prefix []*value.Value, bound map[string]*value.Value) (bool, error)) error {
	n := len(levels)
	type verdict struct {
		asked, rejected bool
		bound           map[string]*value.Value
	}
	verdicts := make([]verdict, n+1)
	rejectedUpTo := func(d int) bool {
		for _, v := range verdicts[:d+1] {
			if v.rejected {
				return true
			}
		}
		return false
	}
	prefix := make([]*value.Value, 0, n)
	var spare map[string]*value.Value // a copy a step rejected with or bound nothing in, emptied
	boundAt := func() (bool, map[string]*value.Value, error) {
		var bound map[string]*value.Value
		for d := 0; d <= n; d++ {
			if steps[d] == nil {
				continue
			}
			if !verdicts[d].asked {
				given := spare
				spare = nil
				if given == nil {
					given = make(map[string]*value.Value, len(bound))
				}
				maps.Copy(given, bound)
				got, kind, err := steps[d](prefix[:d], given)
				if err != nil {
					return false, nil, err
				}
				refused := got == nil
				if len(got) == 0 {
					clear(given)
					spare = given
					got = nil
				}
				verdicts[d] = verdict{asked: true, rejected: refused, bound: got}
				if refused && rejected != nil {
					rejected(prefix[:d], kind)
				}
			}
			if verdicts[d].rejected {
				return false, nil, nil
			}
			if len(verdicts[d].bound) > 0 {
				if bound == nil {
					bound = map[string]*value.Value{}
				}
				maps.Copy(bound, verdicts[d].bound)
			}
		}
		return true, bound, nil
	}
	var grow func(d int) (bool, error)
	grow = func(d int) (bool, error) {
		if d == n {
			ok, bound, err := boundAt()
			if err != nil || !ok {
				return err == nil, err
			}
			return yield(prefix, bound)
		}
		vs, err := levels[d](prefix)
		if err != nil {
			return false, err
		}
		for _, v := range vs {
			prefix = append(prefix, v)
			verdicts[d+1] = verdict{}
			more, err := grow(d + 1)
			prefix = prefix[:len(prefix)-1]
			if err != nil || !more {
				return false, err
			}
			if rejectedUpTo(d) {
				return true, nil
			}
		}
		if kept != nil && !rejectedUpTo(d) {
			kept(prefix, vs)
		}
		return true, nil
	}
	_, err := grow(0)
	return err
}

// keysAmong are the values m has as keys, in values' order; the first of
// values when it has none, so that a step reading the level still meets
// one value and can reject it.
func keysAmong(values []*value.Value, m *value.Value) []*value.Value {
	var out []*value.Value
	for _, v := range values {
		if _, ok := m.Get(v); ok {
			out = append(out, v)
		}
	}
	if len(out) == 0 && len(values) > 0 {
		return values[:1]
	}
	return out
}

// givenValuations are the valuations of an input function: the depths it
// gives and, per valuation, a value per depth.
type givenValuations struct {
	depths     []int
	valuations [][]*value.Value
}

// joined is the natural join of the valuations of given
// (csdfbmc/product.py, joined): every entry, a map of depths to values,
// made of one valuation of each that agree, by kind, on the depths more
// than one gives; a duplicate is one entry. With none given, the one empty
// entry.
func joined(given []givenValuations) []map[int]*value.Value {
	entries := []map[int]*value.Value{{}}
	for _, g := range given {
		var out []map[int]*value.Value
		for _, e := range entries {
			for _, v := range g.valuations {
				agree := true
				for i, d := range g.depths {
					if x, ok := e[d]; ok && !value.Equal(x, v[i]) {
						agree = false
						break
					}
				}
				if !agree {
					continue
				}
				entry := maps.Clone(e)
				for i, d := range g.depths {
					entry[d] = v[i]
				}
				if !slices.ContainsFunc(out, func(o map[int]*value.Value) bool { return maps.EqualFunc(o, entry, value.Equal) }) {
					out = append(out, entry)
				}
			}
		}
		entries = out
	}
	return entries
}

// entryLevels are the levels values names, by their depths, drawn from
// entries: each entry gives a value at every one of those depths, and the
// level at a depth gives, after a prefix, the values of its list that the
// entries agreeing with the prefix at the shallower of those depths give,
// in the list's order; the first of its list when none does. A value an
// entry gives outside the list of its depth makes the entry give none.
func entryLevels(values map[int][]*value.Value, entries []map[int]*value.Value) map[int]levelFn {
	ordered := slices.Sorted(maps.Keys(values))
	index := func(d int, v *value.Value) int {
		return slices.IndexFunc(values[d], func(x *value.Value) bool { return value.Equal(x, v) })
	}
	var places [][]int
	for _, got := range entries {
		p := make([]int, len(ordered))
		ok := true
		for s, d := range ordered {
			if p[s] = index(d, got[d]); p[s] < 0 {
				ok = false
				break
			}
		}
		if ok && !slices.ContainsFunc(places, func(q []int) bool { return slices.Equal(p, q) }) {
			places = append(places, p)
		}
	}
	out := map[int]levelFn{}
	for s, d := range ordered {
		vs := values[d]
		out[d] = func(prefix []*value.Value) ([]*value.Value, error) {
			head := make([]int, s)
			for t, e := range ordered[:s] {
				head[t] = index(e, prefix[e])
			}
			var at []int
			for _, p := range places {
				if slices.Equal(p[:s], head) && !slices.Contains(at, p[s]) {
					at = append(at, p[s])
				}
			}
			slices.Sort(at)
			if len(at) == 0 {
				return vs[:min(1, len(vs))], nil
			}
			got := make([]*value.Value, len(at))
			for i, n := range at {
				got[i] = vs[n]
			}
			return got, nil
		}
	}
	return out
}
