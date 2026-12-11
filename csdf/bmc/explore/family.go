package explore

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/builtins"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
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
	observed builtins.Observed // the fields observedAt each state
}

func familyOf(f core.FamilyStates) *family {
	types := make(map[string]string, len(f.Types))
	for v, t := range f.Types {
		types[v] = t.String()
	}
	fam := &family{init: f.Init, keyType: f.KeyType.String(), states: f.States, vars: f.Vars, types: types, observes: f.Observes, observed: builtins.Observed{}}
	for _, s := range f.States {
		fam.observed[s] = []string{}
		for _, v := range f.Vars[s] {
			if fam.observedAt(s, v) {
				fam.observed[s] = append(fam.observed[s], v)
			}
		}
	}
	return fam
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

// seenByState is what a clause sees of an instance at each local state of
// the families.
func seenByState(families map[string]*family) map[string]value.Seen {
	out := map[string]value.Seen{}
	for _, f := range families {
		obs := f.observation()
		var views []string
		for _, o := range obs {
			if o.IsView() {
				views = append(views, o.Name)
			}
		}
		for _, s := range f.states {
			var sn value.Seen
			sn.Views = views
			if f.observes != nil {
				sn.Fields = map[string]bool{}
				for _, v := range f.vars[s] {
					if f.observedAt(s, v) {
						sn.Fields[v] = true
					}
				}
			}
			for _, o := range obs {
				if o.IsView() && slices.Contains(o.States, s) {
					sn.At = append(sn.At, o.Name)
				}
			}
			out[s] = sn
		}
	}
	return out
}

// Seen is what a clause sees of an instance at each local state of the
// families of m, which an emitted model is written with (csdf/compile):
// transitional until step 1.6 of #515 removes the walk.
func (m *Model) Seen() map[string]value.Seen { return m.seen }

// Observed is, by each local state of the families, what each state of
// its family observes (builtins.Observed), which a field is read of.
func (m *Model) Observed() map[string]builtins.Observed {
	out := map[string]builtins.Observed{}
	for s, f := range m.familyAt {
		out[s] = f.observed
	}
	return out
}
