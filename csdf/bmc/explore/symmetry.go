package explore

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gosymmetry"
	symred "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/symmetry"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

// symmetry is symmetry reduction, as csdfbmc.symmetry takes it: a state
// is stored by one representative of its renamings of the IDs of the
// types the checks module declares SYMMETRIC (docs/CLAUSE_DESIGN.md, Q2
// and O10). The declaration is refused when anything could tell two IDs
// apart: a type not closed under renaming them, a literal naming one, an
// atom the side says tells them apart, a function of the environment
// reading one that renaming does not commute with, or the checks module
// as the side reads it. A state holding an ID where nothing foresaw one
// is refused as the walk meets it.
type symmetry struct {
	m      *Model
	groups [][]string      // the IDs of each symmetric type, sorted, each group once
	idset  *symred.IDs     // the IDs of the groups and their renamings
	ids    map[string]bool // the names that may hold an ID
	fields map[string]bool // the fields that may hold an ID
	// scalarFields are the fields that may be an ID itself.
	scalarFields map[string]bool
	maps         map[string]bool // the maps an ID indexes
	// idTypes are the types a value of which may hold an ID.
	idTypes map[string]bool
	// environment reads the body of a function of the environment.
	environment EnvironmentTellsApart
	// renaming renames a state once the declaration is judged.
	renaming *symred.Renaming
}

// newSymmetry is the symmetry reduction of the walk of m over ts, checks
// and side, the functions the environment leaves given env, asking
// answers what only the glue's language answers: the declaration
// (declaredSymmetry) refused at the first thing judge finds.
func newSymmetry(m *Model, checks glue.Checks, side Side, answers Symmetry, ts typeSet) (*symmetry, error) {
	sy, err := declaredSymmetry(m, checks)
	if err != nil {
		return nil, err
	}
	refuse := func(f symred.Finding) error { return symred.Errorf("%s", f.Why) }
	if err := sy.judge(checks, side, answers, ts, refuse); err != nil {
		return nil, err
	}
	return sy, nil
}

// declaredSymmetry is the symmetry reduction of m as checks declares it,
// unjudged: the groups of the IDs of its symmetric types and what may
// hold one. A declaration that names no type, a type TYPES does not
// declare, an on_demand_record, a type of values not all strings, or
// types overlapping without being the same, is refused: it says no
// groups.
func declaredSymmetry(m *Model, checks glue.Checks) (*symmetry, error) {
	if len(checks.Symmetric) == 0 {
		return nil, symred.Errorf("--symmetry needs the checks module to declare SYMMETRIC, the types whose values may be renamed")
	}
	sy := &symmetry{m: m}
	for _, t := range checks.Symmetric {
		ty, ok := checks.Types[t]
		if !ok {
			return nil, symred.Errorf("SYMMETRIC names %s, which TYPES does not declare", repr(t))
		}
		if !listable(ty.Domain) {
			return nil, symred.Errorf("SYMMETRIC names %s, an on_demand_record; a symmetric type lists its IDs, strings (TYPES = {\"ID\": [\"a\", \"b\"]}): name the type of the record's ID part in SYMMETRIC instead", repr(t))
		}
		var group []string
		for _, v := range *ty.Domain.Values {
			if v.Kind() != value.KindString {
				return nil, symred.Errorf("SYMMETRIC names %s, whose values are not all strings; an ID that is a number cannot be told from a count", repr(t))
			}
			if !slices.Contains(group, v.Str()) {
				group = append(group, v.Str())
			}
		}
		sort.Strings(group)
		known := false
		for _, g := range sy.groups {
			if slices.Equal(g, group) {
				known = true
			} else if shareAnID(g, group) {
				return nil, symred.Errorf("the values of %s overlap those of another symmetric type without being the same", repr(t))
			}
		}
		if !known {
			sy.groups = append(sy.groups, group)
		}
	}
	sy.idset = symred.NewIDs(sy.groups)
	sy.idTypes = map[string]bool{}
	for t, ty := range checks.Types {
		if sy.mayHold(ty.Domain) {
			sy.idTypes[t] = true
		}
	}
	sy.ids, sy.fields, sy.maps = sy.holding(checks)
	a := sy.annotation()
	sy.renaming = symred.New(sy.idset, a.Names, a.Fields, a.Maps, sy.m.vars)
	return sy, nil
}

// at is report telling each finding of no line of the line line.
func at(line int, report func(symred.Finding) error) func(symred.Finding) error {
	return func(f symred.Finding) error {
		if f.Line == 0 {
			f.Line = line
		}
		return report(f)
	}
}

// judge tells report what could tell two IDs of sy apart, each why: a
// literal naming one, a type not closed under renaming them, a function
// nothing decides, an atom or a function of the environment, and the
// checks module, side and answers asked what only the glue's language
// answers. An error report gives ends it.
func (sy *symmetry) judge(checks glue.Checks, side Side, answers Symmetry, ts typeSet, report func(symred.Finding) error) error {
	sy.environment = answers.EnvironmentTellsApart
	if err := sy.checkLiterals(report); err != nil {
		return err
	}
	if err := sy.checkTypes(checks, report); err != nil {
		return err
	}
	if err := sy.checkDecided(checks, report); err != nil {
		return err
	}
	if err := sy.checkAtoms(checks, side, answers.TellsApart, ts, report); err != nil {
		return err
	}
	return sy.checkModule(checks, answers.ModuleTellsApart, report)
}

// sortedKeys are the keys of set, sorted: an empty list of none, not nil,
// so that an annotation writes it [] (as it writes fields), not null.
func sortedKeys(set map[string]bool) []string {
	return append([]string{}, slices.Sorted(maps.Keys(set))...)
}

// shareAnID says whether the groups a and b share an ID.
func shareAnID(a, b []string) bool {
	for _, x := range a {
		if slices.Contains(b, x) {
			return true
		}
	}
	return false
}

// -- what may hold an ID ------------------------------------------------------

// named is an ID v holds, or "".
func (sy *symmetry) named(v *value.Value) string {
	switch v.Kind() {
	case value.KindString:
		if sy.idset.Is(v) {
			return v.Str()
		}
	case value.KindMap:
		for k, x := range v.InOrder() {
			if id := sy.named(k); id != "" {
				return id
			}
			if id := sy.named(x); id != "" {
				return id
			}
		}
	case value.KindTuple, value.KindSet:
		for x := range v.Members() {
			if id := sy.named(x); id != "" {
				return id
			}
		}
	}
	return ""
}

// mayHold says whether a value of d may hold an ID: an on_demand_record's,
// told by its parts.
func (sy *symmetry) mayHold(d glue.Domain) bool {
	if !listable(d) {
		_, parts, _ := recordParts(d)
		for _, p := range parts {
			if sy.mayHold(p) {
				return true
			}
		}
		return false
	}
	return slices.ContainsFunc(*d.Values, sy.idset.Holds)
}

// nameTypes are the types each name of a variable or a field is declared
// of, of the diagram or of an instance of a family.
func (m *Model) nameTypes() map[string][]string {
	out := map[string][]string{}
	add := func(n, t string) {
		if !slices.Contains(out[n], t) {
			out[n] = append(out[n], t)
		}
	}
	for n, t := range m.types {
		add(n, t)
	}
	for i := range m.edges {
		e := &m.edges[i]
		for _, f := range e.fields {
			add(f.Name, e.fieldType(f.Name))
		}
	}
	for _, f := range m.families {
		for n, t := range f.types {
			add(n, t)
		}
	}
	for _, ts := range out {
		sort.Strings(ts)
	}
	return out
}

// holding are the names that may hold an ID, the fields that may, and the
// maps an ID indexes: a name declared of a type a value of which holds
// one; the map of a family whose IDs are of a symmetric type; a map that
// a term that may hold an ID indexes, and what a builtin gives after the
// step from a term that may hold one, to a fixed point.
func (sy *symmetry) holding(checks glue.Checks) (ids, fields, maps map[string]bool) {
	ids, fields, maps = map[string]bool{}, map[string]bool{}, map[string]bool{}
	sy.scalarFields = map[string]bool{}
	// Read by scalar while they grow.
	sy.maps, sy.fields = maps, fields
	nameTypes := sy.m.nameTypes()
	for name, types := range nameTypes {
		for _, t := range types {
			if ty, ok := checks.Types[t]; ok && sy.mayHold(ty.Domain) {
				ids[name] = true
			}
			ty, ok := checks.Types[valueType(t)]
			if !ok {
				ty, ok = checks.Types[t]
			}
			if ok {
				sy.fieldsOf(ty.Domain, fields)
			}
		}
	}
	for _, f := range sy.m.families {
		for v, t := range f.types {
			if ty, ok := checks.Types[t]; ok && sy.mayHold(ty.Domain) {
				fields[v] = true
				if sy.mayBeID(ty.Domain) {
					sy.scalarFields[v] = true
				}
			}
		}
	}
	keyed := map[string]bool{}
	for name, f := range sy.m.families {
		keyed[name] = true
		if slices.Contains(checks.Symmetric, f.keyType) {
			maps[name] = true
			ids[name] = true
		}
	}
	for grown := true; grown; {
		before := [3]int{len(ids), len(fields), len(maps)}
		for _, pc := range sy.m.clauses() {
			_ = conjunctsIn(pc.clause, nil, func(f formula, types []string) error {
				for _, t := range conjunctTerms(f) {
					if ix, ok := t.(clause.Index); ok {
						if fr, ok := ix.Map.(clause.Free); ok && !keyed[fr.Name] && sy.carries(ix.Key, types, ids, fields) {
							maps[fr.Name] = true
						}
					}
				}
				for n := range maps {
					ids[n] = true
				}
				b, ok := f.(builtin)
				if !ok || !slices.ContainsFunc(b.args, func(a clause.Term) bool { return !isPrimed(a) && sy.carries(a, types, ids, fields) }) {
					return nil
				}
				// What a builtin puts after the step is an ID itself only
				// when what it puts it from may be one.
				scalar := slices.ContainsFunc(b.args, func(a clause.Term) bool {
					return !isPrimed(a) && sy.carries(a, types, ids, fields) && sy.scalar(a, types, checks, nameTypes)
				})
				for _, a := range b.args {
					if isPrimed(a) {
						ids[clause.Root(a).(clause.Free).Name] = true
						if fl, ok := a.(clause.Field); ok {
							fields[fl.Name] = true
							if scalar {
								sy.scalarFields[fl.Name] = true
							}
						}
					}
				}
				return nil
			})
		}
		grown = before != [3]int{len(ids), len(fields), len(maps)}
	}
	return ids, fields, maps
}

// fieldsOf adds to fields the fields of the records among the values of
// d that may hold an ID, at any depth, and to scalarFields those that may
// be one: of an on_demand_record by its parts, of listed records by their
// values. Keep in step with _fields_of of csdfbmc/symmetry.py.
func (sy *symmetry) fieldsOf(d glue.Domain, fields map[string]bool) {
	if _, parts, ok := recordParts(d); ok {
		for f, p := range parts {
			if sy.mayHold(p) {
				fields[f] = true
				if sy.mayBeID(p) {
					sy.scalarFields[f] = true
				}
				sy.fieldsOf(p, fields)
			}
		}
		return
	}
	if !listable(d) {
		return
	}
	for _, v := range *d.Values {
		sy.fieldsOfValue(v, fields)
	}
}

func (sy *symmetry) fieldsOfValue(v *value.Value, fields map[string]bool) {
	if v.Kind() != value.KindMap {
		return
	}
	for k, x := range v.Entries() {
		if k.Kind() == value.KindString && sy.idset.Holds(x) {
			fields[k.Str()] = true
			if x.Kind() == value.KindString {
				sy.scalarFields[k.Str()] = true
			}
			sy.fieldsOfValue(x, fields)
		}
	}
}

// mayBeID says whether a value of d may be an ID itself.
func (sy *symmetry) mayBeID(d glue.Domain) bool {
	return listable(d) && slices.ContainsFunc(*d.Values, sy.idset.Is)
}

// valueType is the type of the values of a map declared t, K ⇸ V, or t.
func valueType(t string) string {
	if _, v, ok := strings.Cut(t, "⇸"); ok {
		return strings.TrimSpace(v)
	}
	return t
}

// carries says whether the term t may hold an ID; types are those of the
// enclosing ∃s, innermost last, a variable an ∃ binds holding one when a
// value of its type does. Keep in step with _carries of
// csdfbmc/symmetry.py.
func (sy *symmetry) carries(t clause.Term, types []string, ids, fields map[string]bool) bool {
	switch t := t.(type) {
	case clause.Free:
		return ids[t.Name]
	case clause.Bound:
		return sy.idTypes[types[len(types)-1-t.Index]]
	case clause.Index:
		return sy.carries(t.Map, types, ids, fields)
	case clause.Field:
		return fields[t.Name]
	case clause.App:
		return slices.ContainsFunc(t.Args, func(a clause.Term) bool { return sy.carries(a, types, ids, fields) })
	}
	return false
}

// scalar says whether the term t may be an ID itself, not a collection or
// a record holding one: a name or a variable an ∃ binds when a value of
// its type is one, of a type TYPES does not give when it is a name; any
// other term may. Keep in step with _scalar of csdfbmc/symmetry.py.
func (sy *symmetry) scalar(t clause.Term, types []string, checks glue.Checks, nameTypes map[string][]string) bool {
	var declared []string
	switch t := t.(type) {
	case clause.Free:
		declared = nameTypes[t.Name]
	case clause.Bound:
		declared = []string{types[len(types)-1-t.Index]}
	case clause.Field:
		return sy.scalarFields[t.Name]
	case clause.Index:
		if fr, ok := t.Map.(clause.Free); ok && sy.isMap(fr.Name, nameTypes) {
			return sy.mapKind(fr.Name, checks, nameTypes) == gosymmetry.Valued
		}
		return true
	default:
		return true
	}
	if len(declared) == 0 {
		return true
	}
	for _, u := range declared {
		if strings.Contains(u, "⇸") {
			continue
		}
		ty, ok := checks.Types[u]
		if !ok {
			return true
		}
		if sy.mayBeID(ty.Domain) {
			return true
		}
	}
	return false
}

// kind is what the argument t may hold. Keep in step with _kind of
// csdfbmc/symmetry.py.
func (sy *symmetry) kind(t clause.Term, types []string, checks glue.Checks, nameTypes map[string][]string) Kind {
	if fr, ok := t.(clause.Free); ok && sy.holdingMap(fr.Name, nameTypes) {
		return sy.mapKind(fr.Name, checks, nameTypes)
	}
	if !sy.carries(t, types, sy.ids, sy.fields) {
		return gosymmetry.None
	}
	if sy.scalar(t, types, checks, nameTypes) {
		return gosymmetry.Scalar
	}
	return gosymmetry.Carry
}

// holdingMap says whether m is a map that may hold an ID: one keyed by
// IDs, or a map that holds one in its keys or values, which the request
// names as a map so that a value of it is read as what the map's values
// are. Keep in step with _holding_map of csdfbmc/symmetry.py.
func (sy *symmetry) holdingMap(m string, nameTypes map[string][]string) bool {
	return sy.maps[m] || sy.ids[m] && sy.isMap(m, nameTypes)
}

// isMap says whether m is a map: one keyed by IDs, a family's, or a name
// declared only as K ⇸ V. Keep in step with _is_map of
// csdfbmc/symmetry.py.
func (sy *symmetry) isMap(m string, nameTypes map[string][]string) bool {
	if _, ok := sy.m.families[m]; ok || sy.maps[m] {
		return true
	}
	declared := nameTypes[m]
	return len(declared) > 0 && !slices.ContainsFunc(declared, func(u string) bool { return !strings.Contains(u, "⇸") })
}

// mapKind is what a value of the map m, keyed by IDs, may hold: none
// (gosymmetry.Map), an ID itself (gosymmetry.Valued), or IDs in a record or a
// collection (gosymmetry.RecordValued). An instance of a family is a record
// holding one when a field of it may; a value of a map declared K ⇸ V is
// of V; a value of any other map may be an ID. Keep in step with
// _map_kind of csdfbmc/symmetry.py.
func (sy *symmetry) mapKind(m string, checks glue.Checks, nameTypes map[string][]string) Kind {
	if f, ok := sy.m.families[m]; ok {
		for _, vs := range f.vars {
			if slices.ContainsFunc(vs, func(v string) bool { return sy.fields[v] }) {
				return gosymmetry.RecordValued
			}
		}
		return gosymmetry.Map
	}
	declared := nameTypes[m]
	if len(declared) == 0 {
		return gosymmetry.Valued
	}
	records := false
	for _, t := range declared {
		ty, ok := checks.Types[valueType(t)]
		if !ok || sy.mayBeID(ty.Domain) {
			return gosymmetry.Valued
		}
		if sy.mayHold(ty.Domain) {
			records = true
		}
	}
	if records {
		return gosymmetry.RecordValued
	}
	return gosymmetry.Map
}

// holdingOf is what a symmetric request says of the maps and the params
// besides them, each an argument a: Fields, ScalarFields, and those of
// maps whose values may hold an ID, and of params that may be one.
func holdingOf[A comparable](sy *symmetry, maps, params []A, kind func(A) Kind, scalar func(A) bool) Holding[A] {
	scalarFields := []string{}
	for _, f := range sy.sortedFields() {
		if sy.scalarFields[f] {
			scalarFields = append(scalarFields, f)
		}
	}
	h := Holding[A]{Fields: sy.sortedFields(), ScalarFields: scalarFields, Valued: []A{}, Records: []A{}, Scalars: []A{}}
	for _, m := range maps {
		switch kind(m) {
		case gosymmetry.RecordValued:
			h.Valued, h.Records = append(h.Valued, m), append(h.Records, m)
		case gosymmetry.Valued:
			h.Valued = append(h.Valued, m)
		}
	}
	for _, p := range params {
		if scalar(p) {
			h.Scalars = append(h.Scalars, p)
		}
	}
	return h
}

// sortedFields are the fields that may hold an ID, in order.
func (sy *symmetry) sortedFields() []string {
	out := make([]string, 0, len(sy.fields))
	for f := range sy.fields {
		out = append(out, f)
	}
	sort.Strings(out)
	return out
}

// conjunctTerms are the terms the conjunct f, an atom or a builtin, holds
// at any depth.
func conjunctTerms(f formula) []clause.Term {
	var args []clause.Term
	switch f := f.(type) {
	case *atom:
		args = f.args
	case builtin:
		args = f.args
	}
	var out []clause.Term
	var walk func(t clause.Term)
	walk = func(t clause.Term) {
		out = append(out, t)
		switch t := t.(type) {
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
	for _, a := range args {
		walk(a)
	}
	return out
}

// -- the checks ------------------------------------------------------------------

// checkLiterals refuses a literal of a clause that holds an ID: it names
// one ID as a constant, which renaming would not follow.
func (sy *symmetry) checkLiterals(report func(symred.Finding) error) error {
	for _, pc := range sy.m.clauses() {
		err := conjunctsIn(pc.clause, nil, func(f formula, _ []string) error {
			for _, t := range conjunctTerms(f) {
				if lit, ok := t.(clause.Lit); ok {
					if id := sy.named(sy.m.lits[lit.Text]); id != "" {
						if err := report(symred.Finding{Line: pc.line, Why: fmt.Sprintf("the literal %s names the symmetric ID %s, which tells the IDs apart; drop its type from SYMMETRIC or change the clause", lit.Text, repr(id))}); err != nil {
							return err
						}
					}
				}
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// checkTypes refuses a type whose values renaming the IDs does not keep
// among them.
func (sy *symmetry) checkTypes(checks glue.Checks, report func(symred.Finding) error) error {
	names := make([]string, 0, len(checks.Types))
	for t := range checks.Types {
		names = append(names, t)
	}
	sort.Strings(names)
	for _, t := range names {
		if !sy.closed(checks.Types[t].Domain) {
			if err := report(symred.Finding{Why: fmt.Sprintf("the values of %s are not closed under renaming the symmetric IDs, so they are not interchangeable", repr(t))}); err != nil {
				return err
			}
		}
	}
	return nil
}

// closed says whether renaming the IDs keeps the values of d among them:
// an on_demand_record's when its parts' do.
func (sy *symmetry) closed(d glue.Domain) bool {
	if !listable(d) {
		_, parts, _ := recordParts(d)
		for _, p := range parts {
			if !sy.closed(p) {
				return false
			}
		}
		return true
	}
	held := value.Set(*d.Values...)
	for _, p := range sy.idset.Perms() {
		renamed := make([]*value.Value, 0, held.Len())
		for v := range held.Elems() {
			renamed = append(renamed, value.Rename(v, p))
		}
		if !value.Equal(value.Set(renamed...), held) {
			return false
		}
	}
	return true
}

// checkDecided refuses a function nothing gives, listing every one: a
// function ENVIRONMENT declares, or one a term applies, that ENVIRONMENT
// does not give; then a function a term applies given a truth
// value, which a term cannot take: csdfbmc.environment.check_decided.
func (sy *symmetry) checkDecided(checks glue.Checks, report func(symred.Finding) error) error {
	applied := map[string]bool{}
	for _, pc := range sy.m.clauses() {
		_ = conjunctsIn(pc.clause, nil, func(f formula, _ []string) error {
			for _, t := range conjunctTerms(f) {
				if app, ok := t.(clause.App); ok {
					applied[app.Fn] = true
				}
			}
			return nil
		})
	}
	given := func(n string) bool {
		g := checks.Environment[n]
		return g.Truth != nil || g.Function
	}
	var undecided []string
	for n := range checks.Environment {
		if !given(n) {
			undecided = append(undecided, n)
		}
	}
	for n := range applied {
		if _, declared := checks.Environment[n]; !declared {
			undecided = append(undecided, n)
		}
	}
	if len(undecided) > 0 {
		sort.Strings(undecided)
		names := make([]string, len(undecided))
		for i, n := range undecided {
			names[i] = repr(n)
		}
		return report(symred.Finding{Why: fmt.Sprintf("nothing decides the environment's functions %s; give each in ENVIRONMENT", strings.Join(names, ", "))})
	}
	var terms []string
	for n := range applied {
		terms = append(terms, n)
	}
	sort.Strings(terms)
	for _, n := range terms {
		if g := checks.Environment[n]; g.Truth != nil && !g.Function {
			if err := report(symred.Finding{Why: fmt.Sprintf("the environment function %s is applied in a term, so it needs a function of its arguments, not %s; give it as a function in ENVIRONMENT",
				repr(n), map[bool]string{true: "True", false: "False"}[*g.Truth])}); err != nil {
				return err
			}
		}
	}
	return nil
}

// checkAtoms asks tellsApart of each atom an argument of which may hold an ID,
// or that reads a map an ID indexes, whether it tells the IDs apart, and
// checks each function of the environment reading one.
func (sy *symmetry) checkAtoms(checks glue.Checks, side Side, tellsApart TellsApart, ts typeSet, report func(symred.Finding) error) error {
	asked := map[string]bool{}
	checked := map[string]bool{}
	nameTypes := sy.m.nameTypes()
	for _, pc := range sy.m.clauses() {
		given := func(name string, decide bool, args []clause.Term, types []string) error {
			return sy.checkGiven(name, decide, args, types, checks, side, ts, nameTypes, checked, at(pc.line, report))
		}
		err := conjunctsIn(pc.clause, nil, func(f formula, types []string) error {
			for _, t := range conjunctTerms(f) {
				if app, ok := t.(clause.App); ok && slices.ContainsFunc(app.Args, func(a clause.Term) bool { return sy.carries(a, types, sy.ids, sy.fields) }) {
					if err := given(app.Fn, false, app.Args, types); err != nil {
						return err
					}
				}
			}
			a, ok := f.(*atom)
			if !ok {
				return nil
			}
			params, maps := []int{}, []int{}
			for i, arg := range a.args {
				if fr, ok := arg.(clause.Free); ok && sy.holdingMap(fr.Name, nameTypes) {
					maps = append(maps, i)
				}
			}
			for i, arg := range a.args {
				if !slices.Contains(maps, i) && sy.carries(arg, types, sy.ids, sy.fields) {
					params = append(params, i)
				}
			}
			if _, declared := checks.Environment[a.function]; declared {
				if len(params) > 0 || len(maps) > 0 {
					return given(a.function, true, a.args, types)
				}
				return nil
			}
			h := holdingOf(sy, maps, params,
				func(i int) Kind { return sy.mapKind(a.args[i].(clause.Free).Name, checks, nameTypes) },
				func(i int) bool { return sy.scalar(a.args[i], types, checks, nameTypes) })
			key := fmt.Sprint(a.function, a.wire.Primed, params, maps, h.Valued, h.Records, h.Scalars)
			if asked[key] {
				return nil
			}
			asked[key] = true
			why, err := tellsApart(a.wire, params, maps, h, sy.groups)
			if err != nil {
				return unjudged(err, pc.line, report)
			}
			if why != "" {
				return report(symred.Finding{Line: pc.line, Why: fmt.Sprintf("the atom %s tells the symmetric IDs apart: %s; drop its type from SYMMETRIC or change the atom", repr(a.function), why)})
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// checkGiven refuses a function of the environment reading an ID unless it
// is given a truth value, or a function that renaming the IDs
// of its arguments renames the IDs of its result: f(π x) = π f(x) for
// every renaming π and every value x of its arguments' types. decide says
// it is an atom, whose truth value side decides, rather than a term side
// applies.
func (sy *symmetry) checkGiven(name string, decide bool, args []clause.Term, types []string, checks glue.Checks, side Side, ts typeSet,
	nameTypes map[string][]string, checked map[string]bool, report func(symred.Finding) error) error {
	g, declared := checks.Environment[name]
	if !declared {
		// checkDecided has told it.
		return nil
	}
	if !g.Function {
		return nil
	}
	key := fmt.Sprint(name, args, types)
	if checked[key] {
		return nil
	}
	checked[key] = true
	kinds := make([]Kind, len(args))
	for i, a := range args {
		kinds[i] = sy.kind(a, types, checks, nameTypes)
	}
	h := holdingOf[int](sy, nil, nil, nil, nil)
	why, read, err := sy.environment(name, kinds, h.Fields, h.ScalarFields, sy.groups)
	if err != nil {
		return unjudged(err, 0, report)
	}
	if why != "" {
		return report(symred.Finding{Why: fmt.Sprintf("the function of the environment %s given in ENVIRONMENT tells the symmetric IDs apart: %s; drop its type from SYMMETRIC or change the function", repr(name), why)})
	}
	if read {
		return nil
	}
	domains := make([][]*value.Value, len(args))
	for i, a := range args {
		vs, err := sy.argumentValues(a, types, ts, nameTypes)
		if err != nil {
			return report(symred.Finding{Unjudged: true, Why: fmt.Sprintf("the function of the environment %s reads a symmetric ID, and --symmetry checks a function given by trying every value of its arguments, but an argument has no type to list them (it is of any, or of a type TYPES does not give); give it a constant, pass it a typed name, or drop its type from SYMMETRIC", repr(name))})
		}
		domains[i] = vs
	}
	var lists [][]*value.Value
	for xs := range product(domains) {
		lists = append(lists, slices.Clone(xs))
		for _, p := range sy.idset.Perms() {
			renamed := make([]*value.Value, len(xs))
			for i, x := range xs {
				renamed[i] = value.Rename(x, p)
			}
			lists = append(lists, renamed)
		}
	}
	outs, err := sy.ask(name, decide, lists, side)
	if err != nil {
		return unjudged(err, 0, report)
	}
	stride := 1 + len(sy.idset.Perms())
	for i := 0; i < len(lists); i += stride {
		for j, p := range sy.idset.Perms() {
			want := value.Rename(outs[i], p)
			if got := outs[i+1+j]; !value.Equal(got, want) {
				return report(symred.Finding{Why: fmt.Sprintf("the function of the environment %s given in ENVIRONMENT tells the symmetric IDs apart: of %s it gives %s, of %s not %s; drop its type from SYMMETRIC or change the function",
					repr(name), shownList(lists[i]), outs[i], shownList(lists[i+1+j]), want)})
			}
		}
	}
	return nil
}

// ask is what side gives the function name of each list of values: its
// truth value when decide, else its value.
func (sy *symmetry) ask(name string, decide bool, lists [][]*value.Value, side Side) ([]*value.Value, error) {
	if !decide {
		return side.Apply(name, lists)
	}
	truths, err := side.Decide(name, lists)
	if err != nil {
		return nil, err
	}
	out := make([]*value.Value, len(truths))
	for i, b := range truths {
		if b == nil {
			return nil, fmt.Errorf("ENVIRONMENT gives %q as a function, but it gave no truth value", name)
		}
		out[i] = value.Bool(*b)
	}
	return out, nil
}

func shownList(vs []*value.Value) string {
	parts := make([]string, len(vs))
	for i, v := range vs {
		parts[i] = v.String()
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// argumentValues are the values the argument t of a function of the
// environment ranges over, for checking it: those of its type.
func (sy *symmetry) argumentValues(t clause.Term, types []string, ts typeSet, nameTypes map[string][]string) ([]*value.Value, error) {
	switch t := t.(type) {
	case clause.Free:
		tys, ok := nameTypes[t.Name]
		if !ok {
			break
		}
		var out []*value.Value
		for _, u := range tys {
			vs, err := ts.carrier(u)
			if err != nil {
				return nil, err
			}
			out = append(out, vs...)
		}
		return out, nil
	case clause.Bound:
		return ts.carrier(types[len(types)-1-t.Index])
	}
	return nil, fmt.Errorf("no type")
}

// checkModule asks moduleTellsApart whether the checks module tells the IDs apart.
func (sy *symmetry) checkModule(checks glue.Checks, moduleTellsApart ModuleTellsApart, report func(symred.Finding) error) error {
	var names, maps []string
	nameTypes := sy.m.nameTypes()
	for n := range sy.ids {
		if sy.holdingMap(n, nameTypes) {
			maps = append(maps, n)
		} else {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	sort.Strings(maps)
	h := holdingOf(sy, maps, names,
		func(m string) Kind { return sy.mapKind(m, checks, nameTypes) },
		func(n string) bool { return sy.scalar(clause.Free{Name: n}, nil, checks, nameTypes) })
	why, err := moduleTellsApart(names, maps, h, sy.groups)
	if err != nil {
		return unjudged(err, 0, report)
	}
	if why != "" {
		return report(symred.Finding{Why: why + "; drop its type from SYMMETRIC or change the checks module"})
	}
	return nil
}

// UnansweredError is a question of symmetry the glue cannot be asked,
// such as one it does not answer or a glue not found: Why. The judging
// reports it as a finding unjudged (symmetry.Finding.Unjudged) and goes
// on, keeping what it found; the walk refuses by it.
type UnansweredError struct{ Why string }

func (e *UnansweredError) Error() string { return e.Why }

// unjudged is err told to report as a finding unjudged at line when it
// is an UnansweredError, else err.
func unjudged(err error, line int, report func(symred.Finding) error) error {
	var u *UnansweredError
	if errors.As(err, &u) {
		return report(symred.Finding{Line: line, Why: u.Why, Unjudged: true})
	}
	return err
}

// repr is s as Python's repr writes a string of no quote or backslash,
// as csdfirbmc's messages name it; quoted as Go quotes it otherwise.
func repr(s string) string {
	if strings.ContainsAny(s, "'\\") || !strconv.CanBackquote(s) {
		return strconv.Quote(s)
	}
	return "'" + s + "'"
}

// JudgeSymmetry is what could tell two IDs apart of the declaration of
// SYMMETRIC of checks over the diagram d, side and answers asked what
// only the glue's language answers: the judging csdflint -checks runs,
// whose findings say a declaration that makes --symmetry unsound, or one
// it could not judge (symred.Finding.Unjudged). Checks declaring no
// SYMMETRIC have nothing judged; a declaration that says no groups
// (declaredSymmetry) is its one finding, and a diagram the walk does not
// read, such as one of next-state functions, its one finding unjudged.
// A question the glue cannot be asked (UnansweredError) is a finding
// unjudged, the judging going on. An error is a glue that failed to
// answer.
func JudgeSymmetry(d *core.Diagram, checks glue.Checks, side Side, answers Symmetry) ([]symred.Finding, error) {
	if len(checks.Symmetric) == 0 {
		return nil, nil
	}
	m, err := LoadDiagram(d)
	if err != nil {
		return []symred.Finding{{Why: fmt.Sprintf("the walk does not read the diagram, so nothing is judged of it: %v", err), Unjudged: true}}, nil
	}
	sy, err := declaredSymmetry(m, checks)
	var refused *symred.Error
	if errors.As(err, &refused) {
		return []symred.Finding{{Why: refused.Why}}, nil
	}
	if err != nil {
		return nil, err
	}
	var found []symred.Finding
	collect := func(f symred.Finding) error {
		found = append(found, f)
		return nil
	}
	if err := sy.judge(checks, side, answers, typeSet{types: checks.Types}, collect); err != nil {
		return nil, err
	}
	return found, nil
}

// SymmetryAnnotation is the name of the annotation SymmetryAnnotated
// writes (core.Diagram.Annotations): {"symmetry": core.Symmetry}.
const SymmetryAnnotation = "csdfirsym"

// SymmetryAnnotated is the diagram's JSON raw, as csdfpromote -format json
// prints it, d as read of it, annotated by SymmetryAnnotation with what
// renaming a state reads of the declaration of SYMMETRIC of checks
// (declaredSymmetry): the pass csdfirbmcshrink -symmetry. The declaration is the user's
// assertion, judged by csdflint (JudgeSymmetry), not here; one that says
// no groups is refused by a symmetry.Error saying why. Every other part
// of raw is written as it is read.
func SymmetryAnnotated(raw []byte, d *core.Diagram, checks glue.Checks) ([]byte, error) {
	m, err := LoadDiagram(d)
	if err != nil {
		return nil, fmt.Errorf("explore.SymmetryAnnotated: %w", err)
	}
	sy, err := declaredSymmetry(m, checks)
	if err != nil {
		return nil, err
	}
	return core.Annotate(bytes.NewReader(raw), SymmetryAnnotation, map[string]any{"symmetry": sy.annotation()})
}

// annotation is what renaming a state reads of sy.
func (sy *symmetry) annotation() core.Symmetry {
	return core.Symmetry{Groups: sy.groups, Names: sortedKeys(sy.ids), Fields: sy.sortedFields(), Maps: sortedKeys(sy.maps)}
}
