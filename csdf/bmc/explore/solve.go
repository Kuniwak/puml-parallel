package explore

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/builtins"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
)

// errNoType is the type typ, which TYPES does not give.
func errNoType(typ string) error {
	return fmt.Errorf("no type %q in TYPES, which it ranges over; add it to TYPES", typ)
}

// A location is what a primed term names: x' (locVar), the entry m'[k]
// (locEntry), the state @at says the instance m'[k] is at (locState), or
// the field m'[k].f (locField).
type locKind uint8

const (
	locVar locKind = iota
	locEntry
	locState
	locField
)

type loc struct {
	kind  locKind
	name  string
	key   *value.Value
	field string
}

func (l loc) is(o loc) bool {
	return l.kind == o.kind && l.name == o.name && l.field == o.field &&
		(l.key == nil) == (o.key == nil) && (l.key == nil || value.Equal(l.key, o.key))
}

// assigned is what a post gives a location: a value, the absence of an
// entry, or a local state.
type assigned struct {
	v      *value.Value
	absent bool
	state  string
}

func (a assigned) is(o assigned) bool {
	if a.absent || o.absent || a.v == nil || o.v == nil {
		return a.absent == o.absent && a.state == o.state && (a.v == nil) == (o.v == nil)
	}
	return value.Equal(a.v, o.v)
}

type binding struct {
	at  loc
	val assigned
}

// assignment is what a post gives some locations.
type assignment []binding

func (a assignment) get(l loc) (assigned, bool) {
	for _, b := range a {
		if b.at.is(l) {
			return b.val, true
		}
	}
	return assigned{}, false
}

// conj is a conjunct of a post with the values the ∃s around it bound.
type conj struct {
	f     formula
	bound []*value.Value
}

// frame is an @frame of a map after the step: its base and the keys it
// opens.
type frame struct {
	base *value.Value
	keys []*value.Value
}

// solve gives the valuations of names, the variables of the state after
// the step, that post allows from before (csdfbmc/formula.py, solve): the
// values come from what determines them, an equality with a value after
// the step on one side, @empty, @update, @frame with the entries it opens,
// and the values a post atom allows; a variable nothing determines ranges
// over its type, types giving the type of each variable, but one of
// leftOut no conjunct reads after the step, which takes value.LeftOut
// alone. Every valuation found is checked against the whole post. where
// names the edge in an error.
func solve(ev *evaluator, post []formula, names []string, before map[string]*value.Value, m *Model, leftOut map[string]bool, where string) ([]map[string]*value.Value, error) {
	brs, err := branches(ev, post, nil)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", where, err)
	}
	var out []map[string]*value.Value
	seen := map[uint64][]value.State{}
	for _, br := range brs {
		afters, err := solveBranch(ev, br, names, before, m, leftOut, where)
		if err != nil {
			return nil, err
		}
		for _, after := range afters {
			ev.obs.checked()
			ok, err := holdsAll(ev, br, before, after)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", where, err)
			}
			if !ok {
				continue
			}
			if err := checkInstances(after, m, where); err != nil {
				return nil, err
			}
			key := make(value.State, len(names))
			for i, n := range names {
				key[i] = after[n]
			}
			h := key.Hash()
			if slices.ContainsFunc(seen[h], key.Equal) {
				continue
			}
			seen[h] = append(seen[h], key)
			out = append(out, after)
		}
	}
	return out, nil
}

func holdsAll(ev *evaluator, cs []conj, before, after map[string]*value.Value) (bool, error) {
	for _, c := range cs {
		ok, err := ev.holdsOne(c.f, scope{before: before, after: after, bound: c.bound})
		if err != nil || !ok {
			return false, err
		}
	}
	return true, nil
}

// branches are the conjuncts of post with the values bound for each, one
// list per choice of the values its ∃s bind.
func branches(ev *evaluator, post []formula, bound []*value.Value) ([][]conj, error) {
	out := [][]conj{make([]conj, 0, len(post))}
	for _, f := range post {
		x, ok := f.(exists)
		if !ok {
			// Each list of out is its own: the first is made here, the
			// others by slices.Concat.
			for i := range out {
				out[i] = append(out[i], conj{f: f, bound: bound})
			}
			continue
		}
		vs, err := ev.carrier(x.typ)
		if err != nil {
			return nil, err
		}
		var grown [][]conj
		for _, v := range vs {
			inner, err := branches(ev, x.body, append(slices.Clip(bound), v))
			if err != nil {
				return nil, err
			}
			for _, in := range inner {
				for _, b := range out {
					grown = append(grown, slices.Concat(b, in))
				}
			}
		}
		out = grown
	}
	return out, nil
}

func solveBranch(ev *evaluator, br []conj, names []string, before map[string]*value.Value, m *Model, leftOut map[string]bool, where string) ([]map[string]*value.Value, error) {
	var options [][]assignment
	frames := map[string][]frame{}
	var mentioned []loc
	for _, c := range br {
		for _, arg := range argsOf(c.f) {
			for _, t := range primedTerms(arg) {
				l, ok, err := ev.loc(t, before, c.bound)
				if errors.Is(err, errMissing) {
					return nil, nil
				}
				if err != nil {
					return nil, fmt.Errorf("%s: %w", where, err)
				}
				if !ok {
					return nil, fmt.Errorf("%s: the post reads a value after the step as %s, which is neither a variable, an entry of a map nor a field of an entry", where, show(t))
				}
				if !slices.ContainsFunc(mentioned, l.is) {
					mentioned = append(mentioned, l)
				}
			}
		}
		got, err := determines(ev, c, before, frames, m, where)
		if errors.Is(err, errMissing) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		if got != nil {
			options = append(options, got)
		}
	}
	for _, l := range mentioned {
		if !slices.Contains(names, l.name) {
			return nil, fmt.Errorf("%s: the post gives %s' a value, but %s is no variable of the state after the step", where, l.name, l.name)
		}
	}
	joined := []assignment{{}}
	for _, o := range options {
		joined = join(joined, o)
		if len(joined) == 0 {
			return nil, nil
		}
	}
	var out []map[string]*value.Value
	for _, a := range joined {
		afters, err := assemble(ev, a, names, frames, mentioned, m, leftOut, where, pruning(ev, br, before))
		if err != nil {
			return nil, err
		}
		out = append(out, afters...)
	}
	return out, nil
}

func join(joined, options []assignment) []assignment {
	var out []assignment
	for _, j := range joined {
		for _, o := range options {
			agree := true
			for _, b := range o {
				if v, ok := j.get(b.at); ok && !v.is(b.val) {
					agree = false
					break
				}
			}
			if !agree {
				continue
			}
			merged := append(make(assignment, 0, len(j)+len(o)), j...)
			for _, b := range o {
				if _, ok := merged.get(b.at); !ok {
					merged = append(merged, b)
				}
			}
			out = append(out, merged)
		}
	}
	return out
}

// pruning is what drops, from the valuations of the variables chosen so
// far, those the post is false of already: each time more are chosen, the
// conjuncts of the branch that read no value after the step but theirs,
// from the first on and in order, are evaluated, stopping at the first
// that reads another.
func pruning(ev *evaluator, br []conj, before map[string]*value.Value) func([]map[string]*value.Value, map[string]bool) ([]map[string]*value.Value, error) {
	reads := make([][]string, len(br))
	for i, c := range br {
		reads[i] = primedNames(c.f)
	}
	done := 0
	return func(afters []map[string]*value.Value, chosen map[string]bool) ([]map[string]*value.Value, error) {
		upto := done
		for upto < len(br) && allChosen(reads[upto], chosen) {
			upto++
		}
		ready := br[done:upto]
		done = upto
		var out []map[string]*value.Value
		for _, a := range afters {
			ok, err := holdsAll(ev, ready, before, a)
			if err != nil {
				return nil, err
			}
			if ok {
				out = append(out, a)
			}
		}
		return out, nil
	}
}

func allChosen(names []string, chosen map[string]bool) bool {
	for _, n := range names {
		if !chosen[n] {
			return false
		}
	}
	return true
}

func determines(ev *evaluator, c conj, before map[string]*value.Value, frames map[string][]frame, m *Model, where string) ([]assignment, error) {
	s := scope{before: before, bound: c.bound}
	val := func(t clause.Term) (*value.Value, error) {
		v, err := ev.value(t, s)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", where, err)
		}
		return v, nil
	}
	switch f := c.f.(type) {
	case builtin:
		a := f.args
		switch f.op {
		case clause.OpEq:
			for _, p := range [][2]clause.Term{{a[0], a[1]}, {a[1], a[0]}} {
				if isPrimed(p[0]) && !isPrimed(p[1]) {
					l, _, err := ev.loc(p[0], before, c.bound)
					if err != nil {
						return nil, err
					}
					v, err := val(p[1])
					if err != nil {
						return nil, err
					}
					return []assignment{{{at: l, val: assigned{v: v}}}}, nil
				}
			}
		case clause.OpEmpty:
			if x, ok := primedVar(a[0]); ok {
				return []assignment{{{at: loc{kind: locVar, name: x}, val: assigned{v: value.Map()}}}}, nil
			}
		case clause.OpUpdate:
			if x, ok := primedVar(a[0]); ok && !slices.ContainsFunc(a[1:], isPrimed) {
				vs, err := ev.values(a[1:], s)
				if err != nil {
					return nil, fmt.Errorf("%s: %w", where, err)
				}
				if vs[0].Kind() != value.KindMap {
					return nil, fmt.Errorf("%s: @update of %v, which is not a map", where, vs[0])
				}
				return []assignment{{{at: loc{kind: locVar, name: x}, val: assigned{v: vs[0].Set(vs[1], vs[2])}}}}, nil
			}
		case clause.OpFrame:
			if x, ok := primedVar(a[0]); ok && !slices.ContainsFunc(a[1:], isPrimed) {
				vs, err := ev.values(a[1:], s)
				if err != nil {
					return nil, fmt.Errorf("%s: %w", where, err)
				}
				if vs[0].Kind() != value.KindMap {
					return nil, fmt.Errorf("%s: @frame of %v, which is not a map", where, vs[0])
				}
				frames[x] = append(frames[x], frame{base: vs[0], keys: vs[1:]})
			}
		case clause.OpAt:
			l, ok, err := ev.loc(a[0], before, c.bound)
			if err != nil {
				return nil, err
			}
			if ok && l.kind == locEntry {
				var out []assignment
				for _, st := range f.states {
					out = append(out, assignment{{at: loc{kind: locState, name: l.name, key: l.key}, val: assigned{state: st}}})
				}
				return out, nil
			}
		case clause.OpNotIn:
			if x, ok := primedVar(a[1]); ok && !isPrimed(a[0]) {
				k, err := val(a[0])
				if err != nil {
					return nil, err
				}
				return []assignment{{{at: loc{kind: locEntry, name: x, key: k}, val: assigned{absent: true}}}}, nil
			}
		}
		return nil, nil
	case *atom:
		if !slices.Contains(f.wire.Primed, true) {
			return nil, nil
		}
		var locs []loc
		var beforeArgs []*value.Value
		for i, t := range f.args {
			if f.wire.Primed[i] {
				l, _, err := ev.loc(t, before, c.bound)
				if err != nil {
					return nil, err
				}
				locs = append(locs, l)
				continue
			}
			v, err := val(t)
			if err != nil {
				return nil, err
			}
			beforeArgs = append(beforeArgs, v)
		}
		env := ev.atoms.ofEnvironment(f)
		ts := make([]string, len(locs))
		for i, l := range locs {
			if env && l.kind == locEntry {
				return nil, fmt.Errorf("%s: the environment decides %q over the types of its values after the step, but %s'[%v], an entry, has no type; give its state with @at and its fields instead", where, f.function, l.name, l.key)
			}
			t, err := locType(l, m)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", where, err)
			}
			ts[i] = t
		}
		afters, err := ev.atoms.post(f, beforeArgs, ts)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", where, err)
		}
		out := make([]assignment, 0, len(afters))
		for _, after := range afters {
			if len(after) != len(locs) {
				return nil, fmt.Errorf("%s: the post atom %q gave %v, not one value for each of its %d values after the step", where, f.function, after, len(locs))
			}
			a := make(assignment, len(locs))
			for i, l := range locs {
				a[i] = binding{at: l, val: assigned{v: after[i]}}
			}
			out = append(out, a)
		}
		return out, nil
	}
	return nil, nil
}

// locType is the type of the location l, a variable or a field of an
// instance.
func locType(l loc, m *Model) (string, error) {
	if l.kind == locVar {
		if t, ok := m.types[l.name]; ok {
			return t, nil
		}
		return "", fmt.Errorf("%s has no declared type", l.name)
	}
	if f, ok := m.families[l.name]; ok {
		if t, ok := f.types[l.field]; ok {
			return t, nil
		}
	}
	return "", fmt.Errorf("%s.%s has no declared type", l.name, l.field)
}

// assemble gives the valuations after the step the assignment a makes:
// none when a contradicts itself, and one per value of its type for a
// variable nothing determines.
func assemble(ev *evaluator, a assignment, names []string, frames map[string][]frame, mentioned []loc, m *Model, leftOut map[string]bool, where string,
	prune func([]map[string]*value.Value, map[string]bool) ([]map[string]*value.Value, error)) ([]map[string]*value.Value, error) {
	afters := []map[string]*value.Value{{}}
	chosen := map[string]bool{}
	for _, x := range names {
		chosen[x] = true
		var values []*value.Value
		if v, ok := a.get(loc{kind: locVar, name: x}); ok {
			values = []*value.Value{v.v}
		} else if fs, ok := frames[x]; ok {
			var err error
			values, err = framedChoices(ev, a, x, fs, mentioned, m, where)
			if err != nil {
				return nil, err
			}
			if values == nil {
				return nil, nil
			}
		} else {
			if slices.ContainsFunc(slices.Concat(locsOf(a), mentioned), func(l loc) bool { return l.kind != locVar && l.name == x }) {
				return nil, fmt.Errorf("%s: the post gives %s' only in part; say what the rest is with @frame or @update", where, x)
			}
			t, err := locType(loc{kind: locVar, name: x}, m)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", where, err)
			}
			unread := leftOut[x] && !slices.ContainsFunc(mentioned, loc{kind: locVar, name: x}.is)
			if !unread {
				ev.obs.ranged(x + "'")
			}
			if values, err = ev.carrier(t); err != nil {
				return nil, fmt.Errorf("%s: nothing in the post determines %s', so it ranges over its type %s: %w", where, x, t, err)
			}
			if unread && len(values) > 0 {
				// No conjunct reads x': its value is never looked at.
				values = []*value.Value{value.LeftOut}
			}
		}
		grown := make([]map[string]*value.Value, 0, len(afters)*len(values))
		for _, f := range afters {
			for _, v := range values {
				g := maps.Clone(f)
				g[x] = v
				grown = append(grown, g)
			}
		}
		var err error
		if afters, err = prune(grown, chosen); err != nil {
			return nil, fmt.Errorf("%s: %w", where, err)
		}
	}
	return afters, nil
}

func locsOf(a assignment) []loc {
	out := make([]loc, len(a))
	for i, b := range a {
		out[i] = b.at
	}
	return out
}

// framedChoices are the values of the map x the frames fs and the entries
// a gives make; nil, without an error, when the frames disagree or an
// entry contradicts itself.
func framedChoices(ev *evaluator, a assignment, x string, fs []frame, mentioned []loc, m *Model, where string) ([]*value.Value, error) {
	kept, ok := keptOf(fs)
	if !ok {
		return nil, nil
	}
	choices := []*value.Value{kept}
	for _, k := range fs[0].keys {
		if !allFrames(fs, k) {
			continue
		}
		e, hasEntry := a.get(loc{kind: locEntry, name: x, key: k})
		st, hasState := a.get(loc{kind: locState, name: x, key: k})
		given := map[string]*value.Value{}
		var fields []string
		for _, b := range a {
			if b.at.kind == locField && b.at.name == x && value.Equal(b.at.key, k) {
				given[b.at.field] = b.val.v
				if !slices.Contains(fields, b.at.field) {
					fields = append(fields, b.at.field)
				}
			}
		}
		for _, l := range mentioned {
			if l.kind == locField && l.name == x && value.Equal(l.key, k) && !slices.Contains(fields, l.field) {
				fields = append(fields, l.field)
			}
		}
		hasFields := len(fields) > 0
		switch {
		case hasEntry && e.absent:
			if hasState || hasFields {
				return nil, nil
			}
		case hasEntry:
			for i, c := range choices {
				choices[i] = c.Set(k, e.v)
			}
		case !hasState && hasFields:
			return nil, fmt.Errorf("%s: the post gives fields of %s'[%v] but not its state; say its state by the construct `at` of %s'[…], as its glue writes it", where, x, k, x)
		case !hasState:
			return nil, fmt.Errorf("%s: the post leaves %s'[%v] unconstrained; say by the construct `notin` that it is no key of %s', or by `at` its state, as its glue writes them", where, x, k, x)
		default:
			own, err := ownFields(m, x, k, st.state, where)
			if err != nil {
				return nil, err
			}
			slices.Sort(fields)
			for _, n := range fields {
				if !slices.Contains(own, n) {
					held := strings.Join(own, ", ")
					if held == "" {
						held = "no field"
					}
					return nil, fmt.Errorf("%s: the post gives %s'[%v].%s, but an instance at %s holds only %s", where, x, k, n, st.state, held)
				}
			}
			records := []map[string]*value.Value{maps.Clone(given)}
			for _, n := range own {
				if _, ok := given[n]; ok {
					continue
				}
				t := m.families[x].types[n]
				ev.obs.ranged(fmt.Sprintf("%s'[%s].%s", x, value.PythonRepr(k), n))
				vs, err := ev.carrier(t)
				if err != nil {
					return nil, fmt.Errorf("%s: nothing in the post determines %s'[%v].%s, so it ranges over its type %s: %w", where, x, k, n, t, err)
				}
				var grown []map[string]*value.Value
				for _, r := range records {
					for _, v := range vs {
						g := maps.Clone(r)
						g[n] = v
						grown = append(grown, g)
					}
				}
				records = grown
			}
			var givenOrder []string
			for _, b := range a {
				if b.at.kind == locField && b.at.name == x && value.Equal(b.at.key, k) {
					givenOrder = append(givenOrder, b.at.field)
				}
			}
			var names []string
			for _, n := range slices.Concat(givenOrder, own) {
				if !slices.Contains(names, n) {
					names = append(names, n)
				}
			}
			var next []*value.Value
			for _, c := range choices {
				for _, r := range records {
					entries := make([]value.Entry, 0, len(r))
					for _, n := range names {
						entries = append(entries, value.Entry{Key: value.String(n), Val: r[n]})
					}
					next = append(next, c.Set(k, value.Rec(st.state, value.Map(entries...))))
				}
			}
			choices = next
		}
	}
	return choices, nil
}

// checkInstances refuses a valuation in which the map of a family holds
// what no instance of it is: the value is the post's, not the
// environment's, so it is refused rather than taken for no successor.
func checkInstances(after map[string]*value.Value, m *Model, where string) error {
	names := slices.Sorted(maps.Keys(m.families))
	for _, x := range names {
		v, ok := after[x]
		if !ok {
			continue
		}
		if v.Kind() != value.KindMap {
			return fmt.Errorf("%s: the post gives %s' the value %v, which is no map", where, x, v)
		}
		for k, e := range v.Entries() {
			if why := notAnInstance(m.families[x], e); why != "" {
				return fmt.Errorf("%s: the post gives %s' the entry %v = %v, which no instance of %s is: %s", where, x, k, e, x, why)
			}
		}
	}
	return nil
}

// notAnInstance is why v is no instance of f, empty when it is one.
func notAnInstance(f *family, v *value.Value) string {
	if v.Kind() != value.KindRec {
		return "it is no instance at all"
	}
	s := v.State()
	if !slices.Contains(f.states, s) {
		return s + " is no state of its family"
	}
	if s == f.init {
		return s + " is the start state, which is absence"
	}
	own := f.vars[s]
	if !holdsJust(v.Fields(), own) {
		var held []string
		for k := range v.Fields().Entries() {
			held = append(held, k.Str())
		}
		return fmt.Sprintf("at %s it holds %s, not %s", s, orNone(own), orNone(held))
	}
	return ""
}

// holdsJust says whether the keys of the map fields, each a string, are
// names, each name once or more.
func holdsJust(fields *value.Value, names []string) bool {
	for k := range fields.Entries() {
		if !slices.Contains(names, k.Str()) {
			return false
		}
	}
	for _, n := range names {
		if _, ok := fields.GetString(n); !ok {
			return false
		}
	}
	return true
}

func orNone(names []string) string {
	if len(names) == 0 {
		return "no field"
	}
	return strings.Join(names, ", ")
}

// ownFields are the variables an instance of the map x holds at state.
func ownFields(m *Model, x string, k *value.Value, state, where string) ([]string, error) {
	f, ok := m.families[x]
	if !ok {
		return nil, fmt.Errorf("%s: the post puts %s'[%v] at %s, but %s is the map of no family, so nothing says what an instance there holds", where, x, k, state, x)
	}
	if !slices.Contains(f.states, state) || state == f.init {
		return nil, fmt.Errorf("%s: the post puts %s'[%v] at %s, which is no state an instance of %s may be at", where, x, k, state, x)
	}
	return f.vars[state], nil
}

func allFrames(fs []frame, k *value.Value) bool {
	for _, f := range fs {
		if !builtins.Among(k, f.keys) {
			return false
		}
	}
	return true
}

// keptOf is the map of the entries the frames fix: each key a frame does
// not open has the value its base gives it. ok is false when two bases
// disagree on a key both fix.
func keptOf(fs []frame) (*value.Value, bool) {
	kept := value.Map()
	for _, f := range fs {
		for k := range f.base.InOrder() {
			var fixing []*value.Value
			for _, g := range fs {
				if !builtins.Among(k, g.keys) {
					fixing = append(fixing, g.base)
				}
			}
			if len(fixing) == 0 {
				continue
			}
			first, inFirst := fixing[0].Get(k)
			for _, base := range fixing[1:] {
				v, in := base.Get(k)
				if in != inFirst || (in && !value.Equal(first, v)) {
					return nil, false
				}
			}
			if inFirst {
				kept = kept.Set(k, first)
			}
		}
	}
	return kept, true
}

func argsOf(f formula) []clause.Term {
	switch f := f.(type) {
	case *atom:
		return f.args
	case builtin:
		return f.args
	}
	return nil
}

// isPrimed says whether t is a value after the step: its root is a primed
// variable.
func isPrimed(t clause.Term) bool {
	v, ok := clause.Root(t).(clause.Free)
	return ok && v.Primed
}

func primedVar(t clause.Term) (string, bool) {
	v, ok := t.(clause.Free)
	return v.Name, ok && v.Primed
}

// primedTerms are the primed terms t is or holds as an argument of a
// function, outermost first.
func primedTerms(t clause.Term) []clause.Term {
	if isPrimed(t) {
		return []clause.Term{t}
	}
	if a, ok := t.(clause.App); ok {
		var out []clause.Term
		for _, x := range a.Args {
			out = append(out, primedTerms(x)...)
		}
		return out
	}
	return nil
}

// primedNames are the variables f reads after the step, at any depth.
func primedNames(f formula) []string {
	var out []string
	var walk func(t clause.Term)
	walk = func(t clause.Term) {
		switch t := t.(type) {
		case clause.Free:
			if t.Primed && !slices.Contains(out, t.Name) {
				out = append(out, t.Name)
			}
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
	var walkF func(f formula)
	walkF = func(f formula) {
		if x, ok := f.(exists); ok {
			for _, g := range x.body {
				walkF(g)
			}
			return
		}
		for _, a := range argsOf(f) {
			walk(a)
		}
	}
	walkF(f)
	return out
}

// loc is the location the primed term t names; ok is false for another
// shape. A key is read before the step.
func (ev *evaluator) loc(t clause.Term, before map[string]*value.Value, bound []*value.Value) (loc, bool, error) {
	s := scope{before: before, bound: bound}
	switch t := t.(type) {
	case clause.Free:
		if t.Primed {
			return loc{kind: locVar, name: t.Name}, true, nil
		}
	case clause.Index:
		if x, ok := primedVar(t.Map); ok && !isPrimed(t.Key) {
			k, err := ev.value(t.Key, s)
			if err != nil {
				return loc{}, false, err
			}
			return loc{kind: locEntry, name: x, key: k}, true, nil
		}
	case clause.Field:
		if i, ok := t.Of.(clause.Index); ok {
			if x, ok := primedVar(i.Map); ok && !isPrimed(i.Key) {
				k, err := ev.value(i.Key, s)
				if err != nil {
					return loc{}, false, err
				}
				return loc{kind: locField, name: x, key: k, field: t.Name}, true, nil
			}
		}
	}
	return loc{}, false, nil
}
