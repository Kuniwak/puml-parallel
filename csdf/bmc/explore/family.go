package explore

import (
	"slices"

	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v11/csdf/core"
)

// family is the family of a map: an instance in it is at one of states
// other than init, the start state, which is absence, and holds the vars
// of that state as its fields, of the types types gives. observes is what
// a clause may read of an instance, nil when the local diagram declares
// nothing and everything is observed.
type family struct {
	init     string
	keyType  string // the type of the IDs of the instances
	states   []string
	vars     map[string][]string
	types    map[string]string
	observes *core.Observation
}

func familyOf(f core.FamilyStates) *family {
	types := make(map[string]string, len(f.Types))
	for v, t := range f.Types {
		types[v] = t.String()
	}
	return &family{init: f.Init, keyType: f.KeyType.String(), states: f.States, vars: f.Vars, types: types, observes: f.Observes}
}

// observation is what a clause may read of an instance: observes, or,
// when the local diagram declares nothing, a view of each state but the
// start state, named after it and of it alone, and every variable.
func (f *family) observation() []core.Observable {
	if f.observes != nil {
		return f.observes.Observables
	}
	var out []core.Observable
	for _, s := range f.states {
		if s != f.init {
			out = append(out, core.Observable{Name: s, States: []string{s}})
		}
	}
	for _, s := range f.states {
		for _, v := range f.vars[s] {
			if !slices.ContainsFunc(out, func(o core.Observable) bool { return !o.IsView() && o.Name == v }) {
				out = append(out, core.Observable{Name: v})
			}
		}
	}
	return out
}

// observedAt says whether a clause may read the field v of an instance at
// the state s: s holds v and the observation declares it, every variable
// when it declares nothing.
func (f *family) observedAt(s, v string) bool {
	return slices.Contains(f.vars[s], v) && (f.observes == nil || f.observes.Observes(v))
}

// seen is what a clause sees of an instance at a local state: the fields
// it observes, nil for all; the views it is at; every view of its family.
type seen struct {
	fields    map[string]bool
	at, views []string
}

// seenByState is what a clause sees of an instance at each local state of
// the families.
func seenByState(families map[string]*family) map[string]seen {
	out := map[string]seen{}
	for _, f := range families {
		obs := f.observation()
		var views []string
		for _, o := range obs {
			if o.IsView() {
				views = append(views, o.Name)
			}
		}
		for _, s := range f.states {
			var sn seen
			sn.views = views
			if f.observes != nil {
				sn.fields = map[string]bool{}
				for _, v := range f.vars[s] {
					if f.observedAt(s, v) {
						sn.fields[v] = true
					}
				}
			}
			for _, o := range obs {
				if o.IsView() && slices.Contains(o.States, s) {
					sn.at = append(sn.at, o.Name)
				}
			}
			out[s] = sn
		}
	}
	return out
}

// visible is v as a glue, a ghost update or an invariant sees it: an
// instance at a state byState gives is the instance of the fields it
// observes and the views it is at; at a state it does not, the map of all
// its fields.
func visible(v *value.Value, byState map[string]seen) *value.Value {
	switch v.Kind() {
	case value.KindRec:
		var entries []value.Entry
		s, ok := byState[v.State()]
		for k, x := range v.Fields().InOrder() {
			if ok && s.fields != nil && !s.fields[k.Str()] {
				continue
			}
			entries = append(entries, value.Entry{Key: k, Val: visible(x, byState)})
		}
		if !ok {
			return value.Map(entries...)
		}
		return value.Instance(value.Map(entries...), s.at, s.views)
	case value.KindMap:
		if !holdsRec(v) {
			return v
		}
		var entries []value.Entry
		for k, x := range v.InOrder() {
			entries = append(entries, value.Entry{Key: visible(k, byState), Val: visible(x, byState)})
		}
		return value.Map(entries...)
	case value.KindTuple, value.KindSet:
		if !holdsRec(v) {
			return v
		}
		var elems []*value.Value
		for e := range v.Elems() {
			elems = append(elems, visible(e, byState))
		}
		if v.Kind() == value.KindTuple {
			return value.Tuple(elems...)
		}
		return value.Set(elems...)
	}
	return v
}

// holdsRec says whether v holds a rec at any depth.
func holdsRec(v *value.Value) bool {
	switch v.Kind() {
	case value.KindRec:
		return true
	case value.KindMap:
		for k, x := range v.InOrder() {
			if holdsRec(k) || holdsRec(x) {
				return true
			}
		}
	case value.KindTuple, value.KindSet:
		for e := range v.Elems() {
			if holdsRec(e) {
				return true
			}
		}
	}
	return false
}

// forgetViews is v with every instance as the map of its fields, as the
// walk holds a value a glue gives.
func forgetViews(v *value.Value) *value.Value {
	switch v.Kind() {
	case value.KindInstance:
		return forgetViews(v.Fields())
	case value.KindMap:
		var entries []value.Entry
		for k, x := range v.InOrder() {
			entries = append(entries, value.Entry{Key: forgetViews(k), Val: forgetViews(x)})
		}
		return value.Map(entries...)
	case value.KindTuple, value.KindSet:
		var elems []*value.Value
		for e := range v.Elems() {
			elems = append(elems, forgetViews(e))
		}
		if v.Kind() == value.KindTuple {
			return value.Tuple(elems...)
		}
		return value.Set(elems...)
	}
	return v
}
