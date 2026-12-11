package explore

import (
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
)

// What the equalities of a guard determine of the fields an event
// receives, and the order a step asks the conjuncts in, so that a term is
// computed before a conjunct reads what it binds (csdfbmc/determine.py).

// path is the keys from a variable down to a part of it.
type path []*value.Value

func (p path) equal(q path) bool { return slices.EqualFunc(p, q, value.Equal) }

// overlaps says whether the parts at p and q share a part: one path begins
// the other.
func overlaps(p, q path) bool {
	n := min(len(p), len(q))
	return p[:n].equal(q[:n])
}

// read is what a term reads: the variable name, or its part at path when
// path is not empty.
type read struct {
	name string
	path path
}

func (r read) isPart() bool { return len(r.path) > 0 }

// key tells reads apart.
func (r read) key() string {
	if len(r.path) == 0 {
		return r.name
	}
	var b strings.Builder
	b.WriteString(r.name)
	for _, k := range r.path {
		b.WriteByte(0)
		b.WriteString(k.Kind().String())
		b.WriteByte(1)
		b.WriteString(k.String())
	}
	return b.String()
}

// with is r's part at the key k.
func (r read) with(k *value.Value) read {
	return read{name: r.name, path: append(slices.Clip(r.path), k)}
}

// readSet is a set of reads, by their keys.
type readSet map[string]read

func (s readSet) add(r read)            { s[r.key()] = r }
func (s readSet) has(r read) bool       { _, ok := s[r.key()]; return ok }
func (s readSet) hasName(n string) bool { return s.has(read{name: n}) }

// names are the variables of s, a part as its variable.
func (s readSet) names() map[string]bool {
	out := map[string]bool{}
	for _, r := range s {
		out[r.name] = true
	}
	return out
}

func readSetOf(rs ...read) readSet {
	s := readSet{}
	for _, r := range rs {
		s.add(r)
	}
	return s
}

// primeMode says which variables freeNames gives: those primed or not, or
// both.
type primeMode uint8

const (
	eitherPrimed primeMode = iota
	unprimed
	primedOnly
)

func (m primeMode) admits(primed bool) bool {
	return m == eitherPrimed || primed == (m == primedOnly)
}

// node is what the walks of the terms go over: a term, a conjunct or a
// clause.
type node any

// freeNames are the free variables of n, those mode admits; a part of a
// variable at any depth with every key a literal, as (f, k1, …), when it
// is in parts, and a part of that part as it.
func freeNames(n node, mode primeMode, parts readSet, lits map[string]*value.Value) readSet {
	out := readSet{}
	var walk func(x node)
	walk = func(x node) {
		switch x := x.(type) {
		case clause.Field, clause.Index:
			if len(parts) > 0 {
				if v, keys, ok := literalPath(x.(clause.Term), lits); ok && mode.admits(v.Primed) {
					r := read{name: v.Name, path: keys}
					if parts.has(r) {
						out.add(r)
						return
					}
				}
			}
			if i, ok := x.(clause.Index); ok {
				walk(i.Map)
				walk(i.Key)
			} else {
				walk(x.(clause.Field).Of)
			}
		case clause.Free:
			if mode.admits(x.Primed) {
				out.add(read{name: x.Name})
			}
		case clause.App:
			for _, a := range x.Args {
				walk(a)
			}
		case *atom:
			for _, a := range x.args {
				walk(a)
			}
		case builtin:
			for _, a := range x.args {
				walk(a)
			}
		case exists:
			for _, c := range x.body {
				walk(c)
			}
		case apply:
			for _, a := range slices.Concat(x.args, x.out) {
				walk(a)
			}
		case []formula:
			for _, c := range x {
				walk(c)
			}
		}
	}
	walk(n)
	return out
}

// literalPath is the variable and the keys from it down when t is a part
// of a variable at any depth with every key a literal, f.k1.k2… or
// f["k1"]["k2"]…; ok is false otherwise.
func literalPath(t clause.Term, lits map[string]*value.Value) (clause.Free, path, bool) {
	var keys path
	for {
		switch x := t.(type) {
		case clause.Field:
			keys = append(keys, value.String(x.Name))
			t = x.Of
			continue
		case clause.Index:
			l, ok := x.Key.(clause.Lit)
			if !ok {
				return clause.Free{}, nil, false
			}
			keys = append(keys, lits[l.Text])
			t = x.Map
			continue
		}
		break
	}
	v, ok := t.(clause.Free)
	if !ok || len(keys) == 0 {
		return clause.Free{}, nil, false
	}
	slices.Reverse(keys)
	return v, keys, true
}

// terms are every term n holds at any depth, the conjuncts under ∃ too.
func terms(n node) []clause.Term {
	var out []clause.Term
	var walk func(x node)
	walk = func(x node) {
		switch x := x.(type) {
		case []formula:
			for _, c := range x {
				walk(c)
			}
		case exists:
			walk(x.body)
		case apply:
			for _, a := range slices.Concat(x.args, x.out) {
				walk(a)
			}
		case *atom:
			for _, a := range x.args {
				walk(a)
			}
		case builtin:
			for _, a := range x.args {
				walk(a)
			}
		case clause.Term:
			out = append(out, x)
			switch t := x.(type) {
			case clause.Index:
				walk(t.Map)
				walk(t.Key)
			case clause.Field:
				walk(t.Of)
			case clause.App:
				for _, a := range t.Args {
					walk(a)
				}
			}
		}
	}
	walk(n)
	return out
}

// literalParts are the parts with literal keys n reads, as (f, k1, …).
func literalParts(n node, lits map[string]*value.Value) readSet {
	out := readSet{}
	for _, t := range terms(n) {
		switch t.(type) {
		case clause.Field, clause.Index:
			if v, keys, ok := literalPath(t, lits); ok {
				out.add(read{name: v.Name, path: keys})
			}
		}
	}
	return out
}

// literalReads are the free names of n, each part by literal keys as (f,
// k, …).
func literalReads(n node, mode primeMode, lits map[string]*value.Value) readSet {
	return freeNames(n, mode, literalParts(n, lits), lits)
}

// bind is an equality at its place in the guard binding the field, or its
// part at path when path is not empty, to the value of term.
type bind struct {
	field string
	path  path
	term  clause.Term
	key   string // the key of what it binds
}

// determine gives the equalities of guard that bind a field, by their
// places in it, nil where one binds none (csdfbmc/determine.py,
// determine). A field in ranged, or one the term of an equality before
// reads, ranges.
func determine(guard []formula, fields []string, known, ranged map[string]bool, lits map[string]*value.Value) []*bind {
	order := map[string]int{}
	for i, f := range fields {
		order[f] = i
	}
	readByTerms := map[string]bool{}
	for f := range ranged {
		readByTerms[f] = true
	}
	whole := map[string]bool{}
	parts := map[string][]path{}
	readParts := map[string][]path{}
	closed := map[string]bool{}
	binds := make([]*bind, len(guard))

	bindable := func(f string, p path) bool {
		if _, ok := order[f]; !ok || readByTerms[f] || whole[f] || closed[f] {
			return false
		}
		if len(p) == 0 {
			_, hasParts := parts[f]
			_, hasRead := readParts[f]
			return !hasParts && !hasRead
		}
		return !slices.ContainsFunc(slices.Concat(parts[f], readParts[f]), func(q path) bool { return overlaps(p, q) })
	}
	readAll := func(names readSet) {
		for _, n := range names {
			if _, ok := order[n.name]; !ok {
				continue
			}
			if n.isPart() {
				if !slices.ContainsFunc(readParts[n.name], n.path.equal) {
					readParts[n.name] = append(readParts[n.name], n.path)
				}
				continue
			}
			if _, ok := parts[n.name]; ok {
				closed[n.name] = true
			} else if !whole[n.name] {
				readByTerms[n.name] = true
			}
		}
	}
	for i, c := range guard {
		b := bindOf(c, order, known, bindable, lits)
		if b == nil {
			continue
		}
		binds[i] = b
		if len(b.path) > 0 {
			parts[b.field] = append(parts[b.field], b.path)
		} else {
			whole[b.field] = true
		}
		readAll(literalReads(b.term, eitherPrimed, lits))
	}
	return binds
}

// levelOf is (f, nil) when t is a variable f before the step, (f, keys)
// when it is a part of one at any depth by literal keys; ok is false
// otherwise.
func levelOf(t clause.Term, lits map[string]*value.Value) (read, bool) {
	if v, ok := t.(clause.Free); ok {
		return read{name: v.Name}, !v.Primed
	}
	v, keys, ok := literalPath(t, lits)
	if !ok || v.Primed {
		return read{}, false
	}
	return read{name: v.Name, path: keys}, true
}

// bindOf is the bind c makes, when it is an equality one side of which
// bindable allows and the other a term it may be bound to.
func bindOf(c formula, order map[string]int, known map[string]bool, bindable func(string, path) bool, lits map[string]*value.Value) *bind {
	b, ok := c.(builtin)
	if !ok || b.op != clause.OpEq {
		return nil
	}
	var found *bind
	foundLater := true
	for _, p := range [][2]clause.Term{{b.args[0], b.args[1]}, {b.args[1], b.args[0]}} {
		lv, ok := levelOf(p[0], lits)
		if !ok {
			continue
		}
		y := p[1]
		reads := literalReads(y, unprimed, lits)
		names := reads.names()
		if len(freeNames(y, primedOnly, nil, lits)) > 0 || reads.hasName(lv.name) || readsPart(reads, lv.name, lv.path) || !within(names, known, order) || !bindable(lv.name, lv.path) {
			continue
		}
		later := false
		for g := range names {
			if o, ok := order[g]; ok && o >= order[lv.name] {
				later = true
			}
		}
		if found == nil || (foundLater && !later) {
			found, foundLater = &bind{field: lv.name, path: lv.path, term: y, key: lv.key()}, later
		}
	}
	return found
}

func within(names, known map[string]bool, order map[string]int) bool {
	for n := range names {
		if _, ok := order[n]; !ok && !known[n] {
			return false
		}
	}
	return true
}

// readsPart says whether reads read a part of the field f that shares a
// part with the one at p.
func readsPart(reads readSet, f string, p path) bool {
	for _, n := range reads {
		if n.isPart() && n.name == f && overlaps(n.path, p) {
			return true
		}
	}
	return false
}

// step is a conjunct of a guard as a step of the product asks it: the
// depth of the levels it reads, its place in the guard, and the bind it
// makes, nil for none.
type step struct {
	depth, place int
	b            *bind
}

// place gives the steps of guard and the number of leading steps the
// product asks (csdfbmc/determine.py, place). levels names the levels of
// the product in order. Each step takes the shallowest depth the levels it
// reads and the equalities binding what it reads allow, and the steps go
// in the order of their depths, in boundFirst's order within one.
func place(guard []formula, binds []*bind, levels []read, lits map[string]*value.Value) ([]step, int) {
	depth := map[string]int{}
	parts := readSet{}
	for d, n := range levels {
		depth[n.key()] = d + 1
		parts.add(n)
		if n.isPart() {
			depth[read{name: n.name}.key()] = d + 1
			parts.add(read{name: n.name})
		}
	}
	last := lastParts(binds)
	var steps []step
	at := map[int]int{}
	for _, i := range boundFirst(guard, binds, last, lits) {
		var n node = guard[i]
		b := binds[i]
		if b != nil {
			n = b.term
		}
		reads := freeNames(n, unprimed, parts, lits)
		after := binders(n, binds, last, lits)
		if b != nil && last[b.field] == i && len(b.path) > 0 {
			for _, l := range levels {
				if l.isPart() && l.name == b.field {
					reads.add(l)
				}
			}
			for j, o := range binds {
				if o != nil && len(o.path) > 0 && o.field == b.field && j != i {
					after = append(after, j)
				}
			}
		}
		d := 0
		for k := range reads {
			if e, ok := depth[k]; ok {
				d = max(d, e)
			}
		}
		for _, j := range after {
			if e, ok := at[j]; ok {
				d = max(d, e)
			}
		}
		at[i] = d
		steps = append(steps, step{depth: d, place: i, b: b})
	}
	slices.SortStableFunc(steps, func(s, t step) int { return s.depth - t.depth })
	inside := 0
	for _, s := range steps {
		if s.depth < len(levels) {
			inside++
		}
	}
	for j, s := range steps {
		if s.b != nil && j+1 > inside {
			inside = j + 1
		}
	}
	return steps, inside
}

// lastParts are, per field, the place of the last equality binding a part
// of it.
func lastParts(binds []*bind) map[string]int {
	out := map[string]int{}
	for i, b := range binds {
		if b != nil && len(b.path) > 0 {
			out[b.field] = i
		}
	}
	return out
}

// boundFirst are the places of guard in its order, but a conjunct that
// binds nothing and reads a field or a part a later equality binds right
// after the last such equality.
func boundFirst(guard []formula, binds []*bind, last map[string]int, lits map[string]*value.Value) []int {
	after := map[int][]int{}
	var order []int
	for i, c := range guard {
		if binds[i] == nil {
			j := -1
			for _, k := range binders(c, binds, last, lits) {
				j = max(j, k)
			}
			if j > i {
				after[j] = append(after[j], i)
				continue
			}
		}
		order = append(order, i)
		order = append(order, after[i]...)
		delete(after, i)
	}
	return order
}

// binders are the places of the equalities of binds binding a field or a
// part n reads, the last one binding a part of a field n reads whole
// (csdfbmc/determine.py, _binders); a place may be in it more than once.
func binders(n node, binds []*bind, last map[string]int, lits map[string]*value.Value) []int {
	reads := literalReads(n, unprimed, lits)
	names := reads.names()
	var out []int
	for j, b := range binds {
		if b == nil {
			continue
		}
		if _, ok := names[b.field]; ok && len(b.path) == 0 {
			out = append(out, j)
		}
		if len(b.path) > 0 && readsPart(reads, b.field, b.path) {
			out = append(out, j)
		}
	}
	for _, r := range reads {
		if l, ok := last[r.name]; ok && !r.isPart() {
			out = append(out, l)
		}
	}
	return out
}

// partReads are what n reads before the step, a part as (f, k1, …) when it
// is in parts.
func partReads(n node, parts readSet, lits map[string]*value.Value) readSet {
	return freeNames(n, unprimed, parts, lits)
}

// decidesEarly says whether one of steps reads a part of the field f at a
// depth before the level of its last part.
func decidesEarly(guard []formula, levels []read, steps []step, f string, lits map[string]*value.Value) bool {
	parts := readSet{}
	last := 0
	for d, n := range levels {
		if n.isPart() && n.name == f {
			parts.add(n)
			last = d + 1
		}
	}
	for _, s := range steps {
		if s.depth >= last {
			continue
		}
		for k := range partReads(guard[s.place], parts, lits) {
			if _, ok := parts[k]; ok {
				return true
			}
		}
	}
	return false
}

// levelIndex is the place in levels of the level t is; -1 when t is none.
func levelIndex(t clause.Term, levels []read, lits map[string]*value.Value) int {
	lv, ok := levelOf(t, lits)
	if !ok {
		return -1
	}
	return slices.IndexFunc(levels, func(l read) bool { return l.key() == lv.key() })
}

// draw is a level a membership of the guard decides, with the map term it
// is drawn from.
type draw struct {
	level int
	m     clause.Term
}

// draws are the levels a membership of guard decides, each with the map
// term m of the first @in(t, m) where t is the level and m reads only the
// names known before the step.
func draws(guard []formula, levels []read, known map[string]bool, lits map[string]*value.Value) []draw {
	var out []draw
	for _, c := range guard {
		b, ok := c.(builtin)
		if !ok || b.op != clause.OpIn {
			continue
		}
		t, m := b.args[0], b.args[1]
		d := levelIndex(t, levels, lits)
		if d < 0 || slices.ContainsFunc(out, func(x draw) bool { return x.level == d }) || len(freeNames(m, primedOnly, nil, lits)) > 0 {
			continue
		}
		if all := freeNames(m, unprimed, nil, lits).names(); within(all, known, nil) {
			out = append(out, draw{level: d, m: m})
		}
	}
	return out
}

// keyedDraw is the conjunct at place reading the map m at the field f,
// whose parts at the levels are the records' keys.
type keyedDraw struct {
	place  int
	field  string
	levels []int
	keys   []*value.Value
	m      clause.Term
}

// keyed is the first conjunct of guard, outside an ∃, that reads a map m at
// a field f whose parts range one by one, m[f] anywhere in its terms or
// @in(f, m), m over the names known before the step; nil for none.
func keyed(guard []formula, levels []read, known map[string]bool) *keyedDraw {
	for i, c := range guard {
		if _, ok := c.(exists); ok {
			continue
		}
		for _, fm := range keyings(c) {
			var places []int
			var keys []*value.Value
			oneKey := true
			for d, n := range levels {
				if n.isPart() && n.name == fm.field {
					places = append(places, d)
					keys = append(keys, n.path[0])
					oneKey = oneKey && len(n.path) == 1
				}
			}
			if len(places) > 0 && oneKey && over(fm.m, known, nil, false) {
				return &keyedDraw{place: i, field: fm.field, levels: places, keys: keys, m: fm.m}
			}
		}
	}
	return nil
}

type fieldMap struct {
	field string
	m     clause.Term
}

// keyings are (f, m) for every m[f], f a variable, among the terms of c,
// and for @in(f, m), in the order they are read.
func keyings(c formula) []fieldMap {
	var out []fieldMap
	var args []clause.Term
	switch c := c.(type) {
	case builtin:
		if v, ok := c.args[0].(clause.Free); ok && c.op == clause.OpIn && !v.Primed {
			out = append(out, fieldMap{v.Name, c.args[1]})
		}
		args = c.args
	case *atom:
		args = c.args
	}
	var walk func(t clause.Term)
	walk = func(t clause.Term) {
		switch t := t.(type) {
		case clause.Index:
			walk(t.Map)
			walk(t.Key)
			if v, ok := t.Key.(clause.Free); ok && !v.Primed {
				out = append(out, fieldMap{v.Name, t.Map})
			}
		case clause.Field:
			walk(t.Of)
		case clause.App:
			for _, a := range t.Args {
				walk(a)
			}
		}
	}
	for _, a := range args {
		walk(a)
	}
	return out
}

// witnessDraw is the ∃ at place, ∃ j : typ. @in(j, m) ∧ l = t ∧ …, that
// holds of the values of the levels it binds exactly when they are those
// the terms take at an entry j of m.
type witnessDraw struct {
	place  int
	levels []int
	m      clause.Term
	typ    string
	terms  []clause.Term
}

// witness is the first ∃ of guard that draws levels from the entries of a
// map (csdfbmc/determine.py, witness); nil for none.
func witness(guard []formula, levels []read, known map[string]bool, lits map[string]*value.Value) *witnessDraw {
	for i, c := range guard {
		if x, ok := c.(exists); ok {
			if w := witnessOf(i, x, levels, known, lits); w != nil {
				return w
			}
		}
	}
	return nil
}

func witnessOf(i int, x exists, levels []read, known map[string]bool, lits map[string]*value.Value) *witnessDraw {
	if len(x.body) < 2 {
		return nil
	}
	in, ok := x.body[0].(builtin)
	if !ok || in.op != clause.OpIn {
		return nil
	}
	if j, ok := in.args[0].(clause.Bound); !ok || j.Index != 0 || !over(in.args[1], known, nil, true) {
		return nil
	}
	var bound []int
	var ts []clause.Term
	for _, e := range x.body[1:] {
		eq, ok := e.(builtin)
		if !ok || eq.op != clause.OpEq {
			return nil
		}
		d, t := -1, clause.Term(nil)
		for _, p := range [][2]clause.Term{{eq.args[0], eq.args[1]}, {eq.args[1], eq.args[0]}} {
			if k := levelIndex(p[0], levels, lits); k >= 0 && over(p[1], known, map[int]bool{0: true}, true) {
				d, t = k, p[1]
				break
			}
		}
		if d < 0 || slices.Contains(bound, d) {
			return nil
		}
		bound = append(bound, d)
		ts = append(ts, t)
	}
	if slices.Max(bound)-slices.Min(bound)+1 != len(bound) {
		return nil
	}
	return &witnessDraw{place: i, levels: bound, m: in.args[1], typ: x.typ, terms: ts}
}

// over says whether t is a term over the names known before the step and
// the bound indices given, applying environment functions only when apply
// says so.
func over(t clause.Term, known map[string]bool, indices map[int]bool, apply bool) bool {
	switch t := t.(type) {
	case clause.Free:
		return !t.Primed && known[t.Name]
	case clause.Bound:
		return indices[t.Index]
	case clause.Lit:
		return true
	case clause.Index:
		return over(t.Map, known, indices, apply) && over(t.Key, known, indices, apply)
	case clause.Field:
		return over(t.Of, known, indices, apply)
	case clause.App:
		if !apply {
			return false
		}
		for _, a := range t.Args {
			if !over(a, known, indices, apply) {
				return false
			}
		}
		return true
	}
	return false
}
