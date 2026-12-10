// Package symmetry is the symmetry reduction of a walk or a driver: the
// representative of the renamings of a state by the IDs of the symmetric
// types, once what may hold an ID is judged (explore, csdfirsym).
package symmetry

import (
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// Error is a declaration of SYMMETRIC that symmetry reduction refuses, or
// a state it cannot rename: why.
type Error struct{ Why string }

func (e *Error) Error() string { return e.Why }

// Errorf is the Error saying the format of args.
func Errorf(format string, args ...any) error {
	return &Error{Why: fmt.Sprintf(format, args...)}
}

// Renaming renames the states of a diagram within the groups of IDs: the
// names that may hold an ID, the fields of an instance that may and the
// maps an ID indexes, as the judgement of the declaration found them, and
// the variables of each control state, in order.
type Renaming struct {
	values map[string]bool     // every ID of a group
	perms  []map[string]string // every renaming of the IDs within their groups
	names  map[string]bool
	fields map[string]bool
	maps   map[string]bool
	vars   map[string][]string
}

// New is the renaming of the groups of IDs, each sorted, of a diagram
// whose control states hold vars, names, fields and maps holding the IDs.
func New(groups [][]string, names, fields, maps []string, vars map[string][]string) *Renaming {
	r := &Renaming{values: Values(groups), perms: value.Renamings(groups), names: setOf(names), fields: setOf(fields), maps: setOf(maps), vars: vars}
	return r
}

func setOf(names []string) map[string]bool {
	out := make(map[string]bool, len(names))
	for _, n := range names {
		out[n] = true
	}
	return out
}

// Values are the IDs of the groups.
func Values(groups [][]string) map[string]bool {
	out := map[string]bool{}
	for _, g := range groups {
		for _, id := range g {
			out[id] = true
		}
	}
	return out
}

// Holds says whether v holds an ID of values at any depth.
func Holds(values map[string]bool, v *value.Value) bool {
	switch v.Kind() {
	case value.KindString:
		return values[v.Str()]
	case value.KindRec:
		return Holds(values, v.Fields())
	case value.KindMap:
		for k, x := range v.Entries() {
			if Holds(values, k) || Holds(values, x) {
				return true
			}
		}
	case value.KindTuple, value.KindSet:
		for x := range v.Elems() {
			if Holds(values, x) {
				return true
			}
		}
	}
	return false
}

// check refuses a state holding an ID where nothing foresaw one: the atoms
// reading it were asked whether they tell IDs apart without it.
func (r *Renaming) check(sid string, vars, ghosts []*value.Value) error {
	for i, name := range r.vars[sid] {
		v := vars[i]
		if !r.names[name] && Holds(r.values, v) {
			return unforeseen(sid, fmt.Sprintf("%s holds %s", name, v))
		}
		if r.maps[name] && v.Kind() == value.KindMap {
			for _, x := range v.Entries() {
				if x.Kind() != value.KindRec {
					continue
				}
				for f, fv := range x.Fields().InOrder() {
					if f.Kind() == value.KindString && !r.fields[f.Str()] && Holds(r.values, fv) {
						return unforeseen(sid, fmt.Sprintf("the field %s of an instance in %s holds %s", f.Str(), name, fv))
					}
				}
			}
		}
	}
	for _, g := range ghosts {
		if Holds(r.values, g) {
			return unforeseen(sid, fmt.Sprintf("a ghost holds %s", g))
		}
	}
	return nil
}

func unforeseen(sid, what string) error {
	return Errorf("at %s, %s, an ID of a symmetric type that no type or builtin puts there, so the atoms reading it were not asked whether they tell the IDs apart; give it through a builtin or a typed name, or drop the type from SYMMETRIC", sid, what)
}

// Canonical is the representative of the renamings of the variables of
// the state sid holding vars: the least (value.Compare) of them; the
// ghosts, which hold no ID (check), are kept as they are.
func (r *Renaming) Canonical(sid string, vars, ghosts []*value.Value) ([]*value.Value, error) {
	if err := r.check(sid, vars, ghosts); err != nil {
		return nil, err
	}
	var least []*value.Value
	for _, p := range r.perms {
		renamed := make([]*value.Value, len(vars))
		for i, v := range vars {
			renamed[i] = value.Rename(v, p)
		}
		if least == nil || slices.CompareFunc(renamed, least, value.Compare) < 0 {
			least = renamed
		}
	}
	return least, nil
}

// Representative is the representative of the renamings of a state
// (Canonical), ✓ kept as it is.
func (r *Renaming) Representative() model.Representative {
	return func(s model.State) (model.State, error) {
		if s.Control == model.Tick {
			return s, nil
		}
		least, err := r.Canonical(s.Control, s.Values, s.Ghosts)
		if err != nil {
			return model.State{}, err
		}
		return model.State{Control: s.Control, Values: least, Ghosts: s.Ghosts}, nil
	}
}
