package golang

import (
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/quoted"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
)

// scope is what the clauses of one edge read: the state variables of its
// source, as fields of s, and the fields its event receives, as locals,
// recording which of those a translation used. At is the edge, which names
// the stubs of its atoms.
type scope struct {
	g        *process
	at       site
	vars     map[string]bool
	received map[string]types.Type
	used     map[string]bool
	// bound are the variables bound by the ∃s around the clause translated,
	// the nearest last.
	bound []boundVar
	// ats are the @at conjuncts of the guard of the edge, which say what
	// the instances it reads hold before the step.
	ats []clause.Builtin
}

// boundVar is a variable bound by ∃: its Go name and its type.
type boundVar struct {
	name string
	typ  types.Type
}

// newScope is the scope of the edge of line from src on ev; the start edge
// has no src and no ev.
func (g *process) newScope(at site, src string, ev *core.Event) *scope {
	sc := &scope{g: g, at: at, vars: map[string]bool{}, received: map[string]types.Type{}, used: map[string]bool{}}
	for _, v := range g.d.Vars[src] {
		sc.vars[v] = true
	}
	if ev != nil {
		for i, f := range ev.Fields {
			if !f.Send {
				sc.received[f.Name] = g.d.Channels[ev.Channel][i]
			}
		}
	}
	return sc
}

// typeOf is the type of t: that of a state variable or a field received,
// that of the values of the map an entry is of, that of a variable of the
// family an instance is of, else any.
func (sc *scope) typeOf(t clause.Term) types.Type {
	if b, ok := t.(clause.Bound); ok && b.Index < len(sc.bound) {
		return sc.bound[len(sc.bound)-1-b.Index].typ
	}
	if ix, ok := t.(clause.Index); ok {
		if mt := sc.typeOf(ix.Map); mt.IsMap() {
			return mt.Val()
		}
	}
	if fd, ok := t.(clause.Field); ok {
		if fam := sc.g.familyOf(fd.Of); fam != nil {
			if ft, ok := fam.Types[fd.Name]; ok {
				return ft
			}
		}
	}
	if f, ok := t.(clause.Free); ok {
		if ft, ok := sc.received[f.Name]; ok && !f.Primed {
			return ft
		}
		if vt, ok := sc.g.d.Types[f.Name]; ok {
			return vt
		}
	}
	return types.Named(types.AnyName)
}

// term is t as a Go expression over the values before the step.
func (sc *scope) term(t clause.Term) (string, error) {
	switch t := t.(type) {
	case clause.Free:
		if t.Primed {
			return "", fmt.Errorf("%s' is read before the step is taken", t.Name)
		}
		if _, ok := sc.received[t.Name]; ok {
			sc.used[t.Name] = true
			return localName(t.Name), nil
		}
		if sc.vars[t.Name] {
			return "s." + memberName(t.Name), nil
		}
		return "", fmt.Errorf("%s is neither a state variable of the source nor a field received", t.Name)
	case clause.Bound:
		if t.Index >= len(sc.bound) {
			return "", fmt.Errorf("the index %d is unbound", t.Index)
		}
		return sc.bound[len(sc.bound)-1-t.Index].name, nil
	case clause.Index:
		m, err := sc.term(t.Map)
		if err != nil {
			return "", err
		}
		k, err := sc.term(t.Key)
		if err != nil {
			return "", err
		}
		return m + "[" + k + "]", nil
	case clause.Field:
		inst, err := sc.term(t.Of)
		if err != nil {
			return "", err
		}
		e := fmt.Sprintf("%s[%q]", inst, t.Name)
		if ft := sc.typeOf(t); !ft.IsAny() {
			e += ".(" + goType(ft) + ")"
		}
		return e, nil
	case clause.Lit:
		return literal(t)
	}
	return "", fmt.Errorf("the term %#v is not translated yet", t)
}

// presentField are the conditions that the instance fd reads a field of is
// in its map, and that its state holds the field: a field the state of an
// instance does not observe reads as an entry a map has not.
func (sc *scope) presentField(fd clause.Field) ([]string, error) {
	out, err := sc.present(fd.Of)
	if err != nil {
		return nil, err
	}
	if f, ok := clause.Root(fd.Of).(clause.Free); ok && f.Primed {
		return out, nil
	}
	inst, err := sc.term(fd.Of)
	if err != nil {
		return nil, err
	}
	return append(out, fmt.Sprintf("Has(%s, %q)", inst, fd.Name)), nil
}

// exists is the ∃ ex as a Go boolean expression: whether its body holds of
// one of the values of its type, which the function ValuesOf<Type> of the
// package gives, as another file of it declares the type. Only a type the
// program can list the values of, finitely, is ranged over.
func (sc *scope) exists(ex clause.Exists) (string, error) {
	t := types.Named(ex.Type)
	if strings.Contains(ex.Type, "⇸") || t.IsAny() {
		return "", fmt.Errorf("the construct `exists` over %s ranges over values the program is not given; it is not translated", ex.Type)
	}
	name := sc.boundName(ex.Hint)
	sc.bound = append(sc.bound, boundVar{name: name, typ: t})
	body, err := sc.guard(ex.Body)
	sc.bound = sc.bound[:len(sc.bound)-1]
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("slices.ContainsFunc(ValuesOf%s(), func(%s %s) bool {\nreturn %s\n})", exportedName(ex.Type), name, goType(t), body), nil
}

// boundName is the Go name of a variable bound by ∃ with the hint hint,
// apart from the fields received and the variables bound around it.
func (sc *scope) boundName(hint string) string {
	if hint == "" {
		hint = "x"
	}
	taken := func(n string) bool {
		for r := range sc.received {
			if localName(r) == n {
				return true
			}
		}
		return slices.ContainsFunc(sc.bound, func(b boundVar) bool { return b.name == n })
	}
	name := localName(hint)
	for i := 2; taken(name); i++ {
		name = fmt.Sprintf("%s%d", localName(hint), i)
	}
	return name
}

// terms are ts as Go expressions over the values before the step.
func (sc *scope) terms(ts []clause.Term) ([]string, error) {
	out := make([]string, len(ts))
	for i, t := range ts {
		e, err := sc.term(t)
		if err != nil {
			return nil, err
		}
		out[i] = e
	}
	return out, nil
}

// reads are the conditions that the entries f reads before the step are
// in their maps, as Go boolean expressions: a clause reading an entry its
// map has not is false (docs/CLAUSE_DESIGN.md).
func (sc *scope) reads(f clause.Formula) ([]string, error) {
	if _, ok := f.(clause.Exists); ok {
		return nil, nil
	}
	var out []string
	var err error
	clause.EachTerm(f, func(t clause.Term) {
		if err != nil {
			return
		}
		var ps []string
		ps, err = sc.present(t)
		out = append(out, ps...)
	})
	return out, err
}

// present are the conditions that the entries t reads before the step are
// in their maps, those of the map and the key of an entry before its own.
// An entry of a map after the step is written, not read.
func (sc *scope) present(t clause.Term) ([]string, error) {
	if fd, ok := t.(clause.Field); ok {
		return sc.presentField(fd)
	}
	ix, ok := t.(clause.Index)
	if !ok {
		return nil, nil
	}
	out, err := sc.present(ix.Map)
	if err != nil {
		return nil, err
	}
	ks, err := sc.present(ix.Key)
	if err != nil {
		return nil, err
	}
	out = append(out, ks...)
	if f, ok := clause.Root(ix.Map).(clause.Free); ok && f.Primed {
		return out, nil
	}
	m, err := sc.term(ix.Map)
	if err != nil {
		return nil, err
	}
	k, err := sc.term(ix.Key)
	if err != nil {
		return nil, err
	}
	return append(out, fmt.Sprintf("Has(%s, %s)", m, k)), nil
}

// literal is l as a Go constant: a number or a boolean as it is written,
// and a string quoted.
func literal(l clause.Lit) (string, error) {
	switch {
	case l.Text == "true" || l.Text == "false":
		return l.Text, nil
	case strings.HasPrefix(l.Text, `"`):
		var s string
		if err := json.Unmarshal([]byte(l.Text), &s); err != nil {
			return "", fmt.Errorf("the string %s: %w", l.Text, err)
		}
		return strconv.Quote(s), nil
	case strings.HasPrefix(l.Text, "[") || strings.HasPrefix(l.Text, "{"):
		return "", fmt.Errorf("the literal %s has no Go constant", l.Text)
	}
	return l.Text, nil
}

// guard is the conjunction g as a Go boolean expression, true for none.
func (sc *scope) guard(g clause.And) (string, error) {
	parts := make([]string, len(g.Conjuncts))
	for i, c := range g.Conjuncts {
		p, err := sc.condition(c)
		if err != nil {
			return "", err
		}
		parts[i] = p
	}
	return conjoin(parts), nil
}

// conjoin is the conjunction of the Go boolean expressions parts, those
// that are true left out, and true for none.
func conjoin(parts []string) string {
	parts = slices.DeleteFunc(slices.Clone(parts), func(p string) bool { return p == "true" })
	if len(parts) == 0 {
		return "true"
	}
	return strings.Join(parts, " && ")
}

// condition is the conjunct f as a Go boolean expression, false when it
// reads an entry its map has not.
func (sc *scope) condition(f clause.Formula) (string, error) {
	checks, err := sc.reads(f)
	if err != nil {
		return "", err
	}
	c, err := sc.bareCondition(f)
	if err != nil {
		return "", err
	}
	return conjoin(append(checks, c)), nil
}

// bareCondition is the conjunct f as a Go boolean expression of the
// entries it reads.
func (sc *scope) bareCondition(f clause.Formula) (string, error) {
	if a, ok := f.(clause.Atom); ok {
		return sc.guardStub(a)
	}
	if ex, ok := f.(clause.Exists); ok {
		return sc.exists(ex)
	}
	b, ok := f.(clause.Builtin)
	if !ok {
		return "", fmt.Errorf("the conjunct %s is not translated yet", construct(f))
	}
	args, err := sc.terms(b.Args)
	if err != nil {
		return "", err
	}
	switch b.Op {
	case clause.OpEq:
		return fmt.Sprintf("Equal(%s, %s)", args[0], args[1]), nil
	case clause.OpNe:
		return fmt.Sprintf("!Equal(%s, %s)", args[0], args[1]), nil
	case clause.OpIn:
		return fmt.Sprintf("Has(%s, %s)", args[1], args[0]), nil
	case clause.OpNotIn:
		return fmt.Sprintf("!Has(%s, %s)", args[1], args[0]), nil
	case clause.OpEmpty:
		return fmt.Sprintf("len(%s) == 0", args[0]), nil
	case clause.OpAt:
		return fmt.Sprintf("At(%s, %s)", args[0], quoted.List(b.States)), nil
	}
	return "", fmt.Errorf("the construct `%s` is not translated yet", b.Op)
}

// effects are the values post gives the state variables after the step,
// by name, and the statements that compute those a stub gives: each
// conjunct is an equality of a primed variable and a term over the values
// before the step, an atom, or a builtin of a map after the step (writes).
func (sc *scope) effects(post clause.And) (string, map[string]string, error) {
	var stmts strings.Builder
	out := map[string]string{}
	give := func(v, e string) error {
		if _, twice := out[v]; twice {
			return fmt.Errorf("%s' is given twice", v)
		}
		out[v] = e
		return nil
	}
	w := writes{}
	for _, c := range post.Conjuncts {
		if a, ok := c.(clause.Atom); ok {
			stmt, results, err := sc.postStub(a)
			if err != nil {
				return "", nil, err
			}
			stmts.WriteString(stmt)
			for _, r := range results {
				if r.field != nil {
					if err := w.setField(*r.field, r.local); err != nil {
						return "", nil, err
					}
					continue
				}
				if err := give(r.name, r.local); err != nil {
					return "", nil, err
				}
			}
			continue
		}
		b, ok := c.(clause.Builtin)
		if !ok {
			return "", nil, fmt.Errorf("the conjunct %s is not translated yet", construct(c))
		}
		v, e, err := sc.effect(b, w)
		if err != nil {
			return "", nil, err
		}
		if v == "" {
			continue
		}
		if err := give(v, e); err != nil {
			return "", nil, err
		}
	}
	for _, v := range slices.Sorted(maps.Keys(w)) {
		e, err := sc.written(v, w[v])
		if err != nil {
			return "", nil, err
		}
		if err := give(v, e); err != nil {
			return "", nil, err
		}
	}
	return stmts.String(), out, nil
}

// effect is the variable the builtin b gives a value after the step and
// that value; a builtin that writes an entry of a map, or frames it, is
// recorded in w instead, and gives no variable.
func (sc *scope) effect(b clause.Builtin, w writes) (string, string, error) {
	notYet := fmt.Errorf("the construct `%s` is not translated yet", b.Op)
	switch b.Op {
	case clause.OpEq:
		for i, a := range b.Args {
			rhs, err := sc.term(b.Args[1-i])
			if f, ok := a.(clause.Free); ok && f.Primed {
				return f.Name, rhs, err
			}
			if ix, ok := a.(clause.Index); ok {
				if f, ok := ix.Map.(clause.Free); ok && f.Primed {
					if err != nil {
						return "", "", err
					}
					return "", "", w.setValue(f.Name, ix.Key, rhs)
				}
			}
			if ef, ok := afterField(a); ok {
				if err != nil {
					return "", "", err
				}
				return "", "", w.setField(ef, rhs)
			}
		}
	case clause.OpAt:
		if ix, ok := b.Args[0].(clause.Index); ok {
			if f, ok := ix.Map.(clause.Free); ok && f.Primed {
				if len(b.States) != 1 {
					return "", "", fmt.Errorf("the construct `%s` puts an instance at one of several states, which is not translated yet", b.Op)
				}
				return "", "", w.setState(f.Name, ix.Key, b.States[0])
			}
		}
	case clause.OpUpdate:
		if f, ok := b.Args[0].(clause.Free); ok && f.Primed {
			args, err := sc.terms(b.Args[1:])
			if err != nil {
				return "", "", err
			}
			return f.Name, fmt.Sprintf("With(%s)", strings.Join(args, ", ")), nil
		}
	case clause.OpEmpty:
		if f, ok := b.Args[0].(clause.Free); ok && f.Primed {
			return f.Name, goType(sc.typeOf(f)) + "{}", nil
		}
	case clause.OpNotIn:
		if f, ok := b.Args[1].(clause.Free); ok && f.Primed {
			return "", "", w.remove(f.Name, b.Args[0])
		}
	case clause.OpFrame:
		if f, ok := b.Args[0].(clause.Free); ok && f.Primed {
			base, err := sc.term(b.Args[1])
			if err != nil {
				return "", "", err
			}
			mw := w.of(f.Name)
			if mw.frame != nil {
				return "", "", fmt.Errorf("%s' is framed twice", f.Name)
			}
			mw.frame = &mapFrame{base: base, keys: b.Args[2:]}
			return "", "", nil
		}
	}
	return "", "", notYet
}

// writes are what the builtins of a post say of each map after the step,
// by its name.
type writes map[string]*mapWrites

type mapWrites struct {
	frame   *mapFrame
	entries []mapEntry
}

// mapFrame is a map after the step that agrees with base but at keys.
type mapFrame struct {
	base string
	keys []clause.Term
}

// mapEntry is an entry of a map after the step at key: mapped to value,
// to an instance, or not in the map when remove.
type mapEntry struct {
	key    clause.Term
	value  string
	inst   *instance
	remove bool
}

// instance is an instance of a promoted diagram after the step: at state,
// with the values of fields by their names.
type instance struct {
	state  string
	fields map[string]string
}

// entryField is the field name of the instance of the map m at key after
// the step, m'[key].name.
type entryField struct {
	m    string
	key  clause.Term
	name string
}

// afterField is the field of an instance after the step that t is.
func afterField(t clause.Term) (entryField, bool) {
	fd, ok := t.(clause.Field)
	if !ok {
		return entryField{}, false
	}
	ix, ok := fd.Of.(clause.Index)
	if !ok {
		return entryField{}, false
	}
	f, ok := ix.Map.(clause.Free)
	if !ok || !f.Primed {
		return entryField{}, false
	}
	return entryField{m: f.Name, key: ix.Key, name: fd.Name}, true
}

func (w writes) of(v string) *mapWrites {
	if w[v] == nil {
		w[v] = &mapWrites{}
	}
	return w[v]
}

// at is the entry of the map v after the step at key, the one the post
// already writes there, if any.
func (w writes) at(v string, key clause.Term) *mapEntry {
	mw := w.of(v)
	for i := range mw.entries {
		if reflect.DeepEqual(mw.entries[i].key, key) {
			return &mw.entries[i]
		}
	}
	mw.entries = append(mw.entries, mapEntry{key: key})
	return &mw.entries[len(mw.entries)-1]
}

func (w writes) setValue(v string, key clause.Term, value string) error {
	e := w.at(v, key)
	if e.value != "" || e.inst != nil || e.remove {
		return fmt.Errorf("an entry of %s' is given twice", v)
	}
	e.value = value
	return nil
}

func (w writes) remove(v string, key clause.Term) error {
	e := w.at(v, key)
	if e.value != "" || e.inst != nil {
		return fmt.Errorf("an entry of %s' is given and removed", v)
	}
	e.remove = true
	return nil
}

func (w writes) instance(v string, key clause.Term) (*instance, error) {
	e := w.at(v, key)
	if e.value != "" || e.remove {
		return nil, fmt.Errorf("an entry of %s' is given twice", v)
	}
	if e.inst == nil {
		e.inst = &instance{fields: map[string]string{}}
	}
	return e.inst, nil
}

func (w writes) setState(v string, key clause.Term, state string) error {
	inst, err := w.instance(v, key)
	if err != nil {
		return err
	}
	if inst.state != "" {
		return fmt.Errorf("the state of an instance of %s' is given twice", v)
	}
	inst.state = state
	return nil
}

func (w writes) setField(f entryField, value string) error {
	inst, err := w.instance(f.m, f.key)
	if err != nil {
		return err
	}
	if _, twice := inst.fields[f.name]; twice {
		return fmt.Errorf("the field %s of an instance of %s' is given twice", f.name, f.m)
	}
	inst.fields[f.name] = value
	return nil
}

// written is the value of the map v after the step that mw says: its
// frame's base, or its value before the step, with its entry written. A
// key the frame leaves free and no entry writes may take any value, so
// keeping the base's refines the diagram.
func (sc *scope) written(v string, mw *mapWrites) (string, error) {
	base := "s." + memberName(v)
	if mw.frame != nil {
		base = mw.frame.base
	} else if !sc.vars[v] {
		return "", fmt.Errorf("an entry of %s' is written and the source holds no %s", v, v)
	}
	switch len(mw.entries) {
	case 0:
		return base, nil
	case 1:
	default:
		return "", fmt.Errorf("two entries of %s' are written in one step, which is not translated yet", v)
	}
	e := mw.entries[0]
	if mw.frame != nil && !slices.ContainsFunc(mw.frame.keys, func(k clause.Term) bool { return reflect.DeepEqual(k, e.key) }) {
		return "", fmt.Errorf("an entry of %s' is written at a key its @frame does not leave free, which is not translated yet", v)
	}
	k, err := sc.term(e.key)
	if err != nil {
		return "", err
	}
	switch {
	case e.remove:
		return fmt.Sprintf("Without(%s, %s)", base, k), nil
	case e.inst != nil:
		inst, err := sc.instanceValue(v, e)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("With(%s, %s, %s)", base, k, inst), nil
	}
	return fmt.Sprintf("With(%s, %s, %s)", base, k, e.value), nil
}

// instanceValue is the instance e writes into the map v after the step, as
// a Go map: its state, and each variable of it the post gives or, when the
// guard puts the instance before the step at states that all hold the
// variable, keeps. A variable neither given nor kept could take any value,
// which nothing chooses.
func (sc *scope) instanceValue(v string, e mapEntry) (string, error) {
	fam := sc.g.family(v)
	if fam == nil {
		return "", fmt.Errorf("%s' is written an instance and is no promoted map", v)
	}
	if e.inst.state == "" {
		return "", fmt.Errorf("an instance of %s' is given fields and no state", v)
	}
	vars := fam.Vars[e.inst.state]
	for name := range e.inst.fields {
		if !slices.Contains(vars, name) {
			return "", fmt.Errorf("an instance of %s' at %s is given %s, which %s does not hold", v, e.inst.state, name, e.inst.state)
		}
	}
	parts := []string{fmt.Sprintf("StateKey: %q", e.inst.state)}
	for _, name := range vars {
		val, ok := e.inst.fields[name]
		if !ok {
			kept, err := sc.kept(v, e.key, fam, name)
			if err != nil {
				return "", err
			}
			val = kept
		}
		parts = append(parts, fmt.Sprintf("%q: %s", name, val))
	}
	return "map[string]any{" + strings.Join(parts, ", ") + "}", nil
}

// kept is the value of the field name of the instance of the map v at key
// before the step, when the guard puts it at states that all hold name.
func (sc *scope) kept(v string, key clause.Term, fam *core.FamilyStates, name string) (string, error) {
	for _, at := range sc.ats {
		ix, ok := at.Args[0].(clause.Index)
		if !ok || !reflect.DeepEqual(ix.Map, clause.Free{Name: v}) || !reflect.DeepEqual(ix.Key, key) {
			continue
		}
		if !slices.ContainsFunc(at.States, func(st string) bool { return !slices.Contains(fam.Vars[st], name) }) {
			return sc.term(clause.Field{Of: ix, Name: name})
		}
	}
	return "", fmt.Errorf("the variable %s of an instance of %s' is given no value, and the guard does not say the instance holds it before the step; choosing one is not implemented yet", name, v)
}

// construct names the construct f is, for an error, without writing it:
// a builtin by its operator, an ∃ by the type it ranges over.
func construct(f clause.Formula) string {
	switch c := f.(type) {
	case clause.Builtin:
		return fmt.Sprintf("the construct `%s`", c.Op)
	case clause.Exists:
		return fmt.Sprintf("the construct `exists` over %s", c.Type)
	}
	return fmt.Sprintf("of the kind %T", f)
}

// goType is t as a Go type: a named type by its name, which the program
// declares, any as any, and a map type as a Go map.
func goType(t types.Type) string {
	switch {
	case t.IsMap():
		return "map[" + goType(t.Key()) + "]" + goType(t.Val())
	case t.IsAny():
		return "any"
	}
	return t.Name()
}
