package value

import "slices"

// Renamings are the renamings of the strings of groups, each within its
// group: the product of the permutations of each, the first group
// innermost.
func Renamings(groups [][]string) []map[string]string {
	out := []map[string]string{{}}
	for _, g := range groups {
		var next []map[string]string
		for _, p := range Permutations(g) {
			for _, r := range out {
				q := make(map[string]string, len(r)+len(g))
				for k, v := range r {
					q[k] = v
				}
				for i, id := range g {
					q[id] = p[i]
				}
				next = append(next, q)
			}
		}
		out = next
	}
	return out
}

// Permutations are the orders of xs.
func Permutations(xs []string) [][]string {
	if len(xs) <= 1 {
		return [][]string{slices.Clone(xs)}
	}
	var out [][]string
	for i := range xs {
		rest := slices.Concat(xs[:i], xs[i+1:])
		for _, p := range Permutations(rest) {
			out = append(out, append([]string{xs[i]}, p...))
		}
	}
	return out
}

// Rename is v with each string at any depth that perm maps renamed to
// what it maps it to: in a tuple, a set, the keys and values of a map and
// the fields of a rec.
func Rename(v *Value, perm map[string]string) *Value {
	switch v.Kind() {
	case KindString:
		if to, ok := perm[v.Str()]; ok && to != v.Str() {
			return String(to)
		}
	case KindRec:
		return Rec(v.State(), Rename(v.Fields(), perm))
	case KindMap:
		var entries []Entry
		for k, x := range v.InOrder() {
			entries = append(entries, Entry{Key: Rename(k, perm), Val: Rename(x, perm)})
		}
		return Map(entries...)
	case KindTuple:
		var elems []*Value
		for x := range v.Elems() {
			elems = append(elems, Rename(x, perm))
		}
		return Tuple(elems...)
	case KindSet:
		var elems []*Value
		for x := range v.Members() {
			elems = append(elems, Rename(x, perm))
		}
		return Set(elems...)
	}
	return v
}
