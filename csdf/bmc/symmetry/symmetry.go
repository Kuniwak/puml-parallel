// Package symmetry is the symmetry reduction of a walk or a driver: the
// representative of the renamings of a state by the IDs of the symmetric
// types, once what may hold an ID is judged (explore, csdfirbmcshrink -symmetry).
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

// Finding is a thing the judging of a declaration of SYMMETRIC finds
// (explore.JudgeSymmetry), which csdflint reports: Why, of the clause of
// the edge drawn at Line, 0 of the whole declaration; Unjudged when what
// it says could not be judged, rather than found to tell two IDs apart.
type Finding struct {
	Line     int
	Why      string
	Unjudged bool
}

// IDs are the groups of IDs of the symmetric types, each sorted: every ID
// of a group, and every renaming of the IDs within their groups.
type IDs struct {
	Groups [][]string
	values map[string]bool
	perms  []map[string]string
}

// NewIDs are the IDs of groups.
func NewIDs(groups [][]string) *IDs {
	values := map[string]bool{}
	for _, g := range groups {
		for _, id := range g {
			values[id] = true
		}
	}
	return &IDs{Groups: groups, values: values, perms: value.Renamings(groups)}
}

// Perms are every renaming of the IDs within their groups.
func (ids *IDs) Perms() []map[string]string { return ids.perms }

// Is says whether v is an ID itself.
func (ids *IDs) Is(v *value.Value) bool { return v.Kind() == value.KindString && ids.values[v.Str()] }

// Holds says whether v holds an ID at any depth.
func (ids *IDs) Holds(v *value.Value) bool {
	switch v.Kind() {
	case value.KindString:
		return ids.values[v.Str()]
	case value.KindRec:
		return ids.Holds(v.Fields())
	case value.KindMap:
		for k, x := range v.Entries() {
			if ids.Holds(k) || ids.Holds(x) {
				return true
			}
		}
	case value.KindTuple, value.KindSet:
		for x := range v.Elems() {
			if ids.Holds(x) {
				return true
			}
		}
	}
	return false
}

// Renaming renames the states of a diagram within the groups of IDs: the
// names that may hold an ID, the fields of an instance that may and the
// maps an ID indexes, as the judgement of the declaration found them, and
// the variables of each control state, in order.
type Renaming struct {
	ids    *IDs
	names  map[string]bool
	fields map[string]bool
	maps   map[string]bool
	vars   map[string][]string
}

// New is the renaming of ids of a diagram whose control states hold
// vars, names, fields and maps holding the IDs.
func New(ids *IDs, names, fields, maps []string, vars map[string][]string) *Renaming {
	return &Renaming{ids: ids, names: setOf(names), fields: setOf(fields), maps: setOf(maps), vars: vars}
}

func setOf(names []string) map[string]bool {
	out := make(map[string]bool, len(names))
	for _, n := range names {
		out[n] = true
	}
	return out
}

// check refuses a state holding an ID where nothing foresaw one: the atoms
// reading it were asked whether they tell IDs apart without it.
func (r *Renaming) check(sid string, vars, ghosts []*value.Value) error {
	for i, name := range r.vars[sid] {
		v := vars[i]
		if !r.names[name] && r.ids.Holds(v) {
			return unforeseen(sid, fmt.Sprintf("%s holds %s", name, v))
		}
		if r.maps[name] && v.Kind() == value.KindMap {
			for _, x := range v.Entries() {
				if x.Kind() != value.KindRec {
					continue
				}
				for f, fv := range x.Fields().InOrder() {
					if f.Kind() == value.KindString && !r.fields[f.Str()] && r.ids.Holds(fv) {
						return unforeseen(sid, fmt.Sprintf("the field %s of an instance in %s holds %s", f.Str(), name, fv))
					}
				}
			}
		}
	}
	for _, g := range ghosts {
		if r.ids.Holds(g) {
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
	for _, p := range r.ids.perms {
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
