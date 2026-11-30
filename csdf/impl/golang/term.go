package golang

import (
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v9/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v9/csdf/core"
	"github.com/Kuniwak/puml-parallel/v9/csdf/types"
)

// scope is what the clauses of one edge read: the state variables of its
// source, as fields of s, and the fields its event receives, as locals,
// recording which of those a translation used. Line is the line of the
// edge, which names the stubs of its atoms.
type scope struct {
	g        *process
	line     int
	vars     map[string]bool
	received map[string]types.Type
	used     map[string]bool
}

// newScope is the scope of the edge of line from src on ev; the start edge
// has no src and no ev.
func (g *process) newScope(line int, src string, ev *core.Event) *scope {
	sc := &scope{g: g, line: line, vars: map[string]bool{}, received: map[string]types.Type{}, used: map[string]bool{}}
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
// that of the values of the map an entry is of, else any.
func (sc *scope) typeOf(t clause.Term) types.Type {
	if ix, ok := t.(clause.Index); ok {
		if mt := sc.typeOf(ix.Map); mt.IsMap() {
			return mt.Val()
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
	case clause.Lit:
		return literal(t)
	}
	return "", fmt.Errorf("the term %#v is not translated yet", t)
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
	b, ok := f.(clause.Builtin)
	if !ok {
		return "", fmt.Errorf("the conjunct %s is not translated yet", printed(f))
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
	}
	return "", fmt.Errorf("the builtin %s is not translated yet", printed(f))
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
				if err := give(r.name, r.local); err != nil {
					return "", nil, err
				}
			}
			continue
		}
		b, ok := c.(clause.Builtin)
		if !ok {
			return "", nil, fmt.Errorf("the conjunct %s is not translated yet", printed(c))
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
	notYet := fmt.Errorf("the conjunct %s is not translated yet", printed(b))
	switch b.Op {
	case clause.OpEq:
		for i, a := range b.Args {
			rhs, err := sc.term(b.Args[1-i])
			if f, ok := a.(clause.Free); ok && f.Primed {
				return f.Name, rhs, err
			}
			if ix, ok := a.(clause.Index); ok {
				if f, ok := ix.Map.(clause.Free); ok && f.Primed {
					return "", "", w.entry(f.Name, mapEntry{key: ix.Key, value: rhs}, err)
				}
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
			return "", "", w.entry(f.Name, mapEntry{key: b.Args[0], remove: true}, nil)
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

// mapEntry is an entry of a map after the step: key mapped to value, or
// not in the map when remove.
type mapEntry struct {
	key    clause.Term
	value  string
	remove bool
}

func (w writes) of(v string) *mapWrites {
	if w[v] == nil {
		w[v] = &mapWrites{}
	}
	return w[v]
}

func (w writes) entry(v string, e mapEntry, err error) error {
	if err != nil {
		return err
	}
	w.of(v).entries = append(w.of(v).entries, e)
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
	if e.remove {
		return fmt.Sprintf("Without(%s, %s)", base, k), nil
	}
	return fmt.Sprintf("With(%s, %s, %s)", base, k, e.value), nil
}

func printed(f clause.Formula) string {
	s, err := clause.Print(f)
	if err != nil {
		return fmt.Sprintf("%#v", f)
	}
	return s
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
