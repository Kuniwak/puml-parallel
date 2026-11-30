package golang

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v9/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v9/csdf/types"
)

// stub is the Go function of an atom that is not translated: a guard atom
// is a predicate of the values its holes read, and a post atom a function
// from the values before the step its holes read to the values after it.
// Every atom written as one, in the same role and of the same types, calls
// one stub (docs/CLAUSE_DESIGN.md, P15). Its body panics with the atom's
// text until it is written.
type stub struct {
	name    string
	text    string
	params  []param
	results []param
	guard   bool
}

type param struct {
	name string
	typ  types.Type
}

// stubs are the stubs of a program in the order they are first called.
type stubs struct {
	list  []*stub
	byKey map[string]*stub
	names map[string]bool
}

// result is a value a post stub gives: the variable name after the step,
// in the local holding it.
type result struct{ name, local string }

// guardStub is the call of the stub of the guard atom a.
func (sc *scope) guardStub(a clause.Atom) (string, error) {
	fn, err := clause.FunctionOf(a)
	if err != nil {
		return "", err
	}
	var params []param
	var args []string
	for i, t := range fn.Args {
		e, err := sc.term(t)
		if err != nil {
			return "", err
		}
		args = append(args, e)
		params = append(params, param{name: paramName(t, i), typ: sc.typeOf(t)})
	}
	st, err := sc.g.stubs.of(fn.Name, sc.line, a, &stub{guard: true, params: params})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s(%s)", st.name, strings.Join(args, ", ")), nil
}

// postStub is the statement calling the stub of the post atom a, and the
// values it gives.
func (sc *scope) postStub(a clause.Atom) (string, []result, error) {
	fn, err := clause.FunctionOf(a)
	if err != nil {
		return "", nil, err
	}
	var params, rs []param
	var args, locals []string
	var results []result
	for i, t := range fn.Args {
		f, ok := t.(clause.Free)
		if ok && f.Primed {
			local := localName(f.Name + "Next")
			rs = append(rs, param{name: local, typ: sc.typeOf(f)})
			locals = append(locals, local)
			results = append(results, result{name: f.Name, local: local})
			continue
		}
		if readsAfter(t) {
			return "", nil, fmt.Errorf("the atom %s reads a value after the step other than a state variable", printed(a))
		}
		e, err := sc.term(t)
		if err != nil {
			return "", nil, err
		}
		args = append(args, e)
		params = append(params, param{name: paramName(t, i), typ: sc.typeOf(t)})
	}
	st, err := sc.g.stubs.of(fn.Name, sc.line, a, &stub{params: params, results: rs})
	if err != nil {
		return "", nil, err
	}
	return fmt.Sprintf("%s := %s(%s)\n", strings.Join(locals, ", "), st.name, strings.Join(args, ", ")), results, nil
}

// of is the stub of the function fn, the atom a of the edge of line, of
// the shape want: the one already made of that shape, or want, named
// after its role and line.
func (ss *stubs) of(fn string, line int, a clause.Atom, want *stub) (*stub, error) {
	key := fn + "\x00" + want.signature()
	if st, ok := ss.byKey[key]; ok {
		return st, nil
	}
	text, err := clause.Print(a)
	if err != nil {
		return nil, err
	}
	want.text = text
	role := "post"
	if want.guard {
		role = "guard"
	}
	want.name = fmt.Sprintf("%sL%d", role, line)
	for n := 2; ss.names[want.name]; n++ {
		want.name = fmt.Sprintf("%sL%d_%d", role, line, n)
	}
	if ss.byKey == nil {
		ss.byKey, ss.names = map[string]*stub{}, map[string]bool{}
	}
	ss.byKey[key], ss.names[want.name] = want, true
	ss.list = append(ss.list, want)
	return want, nil
}

// signature tells apart stubs of one function: its role and the types it
// takes and gives.
func (st *stub) signature() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%t", st.guard)
	for _, p := range st.params {
		b.WriteString(" " + p.typ.String())
	}
	b.WriteString(" ->")
	for _, r := range st.results {
		b.WriteString(" " + r.typ.String())
	}
	return b.String()
}

// paramName is the name of the parameter taking the term t, the i-th
// argument of an atom: a variable's own, else arg and i.
func paramName(t clause.Term, i int) string {
	if f, ok := t.(clause.Free); ok {
		return localName(f.Name)
	}
	return fmt.Sprintf("arg%d", i)
}

func (ss *stubs) write(b *strings.Builder) {
	for _, st := range ss.list {
		st.write(b)
	}
}

func (st *stub) write(b *strings.Builder) {
	role := "post"
	if st.guard {
		role = "guard"
	}
	fmt.Fprintf(b, "// %s is the %s atom\n//\n//\t%s\n//\n// and every %s atom written as it.\n", st.name, role, st.text, role)
	fmt.Fprintf(b, "func %s(%s)", st.name, paramList(st.params))
	switch {
	case st.guard:
		b.WriteString(" bool")
	default:
		fmt.Fprintf(b, " (%s)", paramList(st.results))
	}
	fmt.Fprintf(b, " {\n\tpanic(%s)\n}\n\n", strconv.Quote("unimplemented: "+st.text))
}

func paramList(ps []param) string {
	parts := make([]string, len(ps))
	for i, p := range ps {
		parts[i] = p.name + " " + goType(p.typ)
	}
	return strings.Join(parts, ", ")
}

// readsAfter says whether t reads a value after the step.
func readsAfter(t clause.Term) bool {
	primed := false
	clause.MapTerm(t, 0, func(v clause.Term, _ int) clause.Term {
		if f, ok := v.(clause.Free); ok && f.Primed {
			primed = true
		}
		return v
	})
	return primed
}
