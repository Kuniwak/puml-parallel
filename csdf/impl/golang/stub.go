package golang

import (
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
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
	// body is the body of the function, the atom in Go when the clauses
	// are written in Go, else empty.
	body string
	// calls are the edges whose clauses call it, each once.
	calls []call
}

// call is an edge calling a stub: its process and the edge.
type call struct {
	p  *process
	at site
}

type param struct {
	name string
	typ  types.Type
}

// stubs are the stubs of a program in the order they are first called.
type stubs struct {
	// qualified says whether a stub is named after the process of its
	// first call too, for a program of several processes.
	qualified bool
	// spell writes a clause as the glue of its diagram spells it.
	spell core.Spell
	list  []*stub
	byKey map[string]*stub
	names map[string]bool
}

// result is a value a post stub gives: the variable name after the step,
// or the field of an instance after it, in the local holding it.
type result struct {
	name, local string
	field       *entryField
}

// guardStub is the call of the stub of the guard atom a.
func (sc *scope) guardStub(a clause.Atom) (string, error) {
	fn, err := clause.FunctionOf(a)
	if err != nil {
		return "", err
	}
	var params []param
	var args, names []string
	for i, t := range fn.Args {
		e, err := sc.term(t)
		if err != nil {
			return "", err
		}
		args = append(args, e)
		names = append(names, paramName(t, i))
		params = append(params, param{name: names[i], typ: sc.typeOf(t)})
	}
	want := &stub{guard: true, params: params}
	if sc.g.goAtoms {
		want.body = "return " + goText(a, fn.Args, names)
	}
	st, err := sc.g.stubs.of(fn.Name, call{p: sc.g, at: sc.at}, a, want)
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
	var args, locals, names []string
	var results []result
	for i, t := range fn.Args {
		f, ok := t.(clause.Free)
		if ok && f.Primed {
			local := localName(f.Name + "Next")
			names = append(names, local)
			rs = append(rs, param{name: local, typ: sc.typeOf(f)})
			locals = append(locals, local)
			results = append(results, result{name: f.Name, local: local})
			continue
		}
		if ef, ok := afterField(t); ok {
			local := localName(ef.name + "Next")
			names = append(names, local)
			rs = append(rs, param{name: local, typ: sc.typeOf(t)})
			locals = append(locals, local)
			results = append(results, result{local: local, field: &ef})
			continue
		}
		if readsAfter(t) {
			text, err := sc.g.stubs.shown(clause.And{Conjuncts: []clause.Formula{a}}, core.RolePost, sc.g.d.Language)
			if err != nil {
				return "", nil, err
			}
			return "", nil, fmt.Errorf("the atom %s reads a value after the step other than a state variable", text)
		}
		e, err := sc.term(t)
		if err != nil {
			return "", nil, err
		}
		args = append(args, e)
		names = append(names, paramName(t, i))
		params = append(params, param{name: names[i], typ: sc.typeOf(t)})
	}
	want := &stub{params: params, results: rs}
	if sc.g.goAtoms {
		if e, ok := goPostValue(a, fn.Args, names); ok && len(rs) == 1 {
			want.body = "return " + e
		}
	}
	st, err := sc.g.stubs.of(fn.Name, call{p: sc.g, at: sc.at}, a, want)
	if err != nil {
		return "", nil, err
	}
	return fmt.Sprintf("%s := %s(%s)\n", strings.Join(locals, ", "), st.name, strings.Join(args, ", ")), results, nil
}

// of is the stub of the function fn, the atom a of the edge of c, of
// the shape want: the one already made of that shape, or want, named
// after its role and its edge (site.tag).
func (ss *stubs) of(fn string, c call, a clause.Atom, want *stub) (*stub, error) {
	key := fn + "\x00" + want.signature()
	if st, ok := ss.byKey[key]; ok {
		if !slices.Contains(st.calls, c) {
			st.calls = append(st.calls, c)
		}
		return st, nil
	}
	want.calls = []call{c}
	role := core.RolePost
	if want.guard {
		role = core.RoleGuard
	}
	text, err := ss.shown(clause.And{Conjuncts: []clause.Formula{a}}, role, c.p.d.Language)
	if err != nil {
		return nil, err
	}
	want.text = text
	prefix := string(role)
	if ss.qualified {
		prefix += c.p.name
	}
	want.name = prefix + c.at.tag()
	for n := 2; ss.names[want.name]; n++ {
		want.name = fmt.Sprintf("%s%s_%d", prefix, c.at.tag(), n)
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

func (ss *stubs) write(b *strings.Builder) error {
	for _, st := range ss.list {
		if err := st.write(b, ss); err != nil {
			return err
		}
	}
	return nil
}

// spelled is f, of the role role in a diagram recording lang, as the glue
// of that diagram spells it: the text of each conjunct it writes.
func (ss *stubs) spelled(f clause.And, role core.Role, lang *core.Language) ([]string, error) {
	written, err := ss.spell(f, role, lang)
	if err != nil {
		return nil, err
	}
	texts := make([]string, len(written.Conjuncts))
	for i, c := range written.Conjuncts {
		texts[i], err = clause.WrittenText(clause.And{Conjuncts: []clause.Formula{c}})
		if err != nil {
			return nil, err
		}
	}
	return texts, nil
}

// shown is f as spelled gives it, for an error: the text of its one
// conjunct, else the text of each on a line of its own.
func (ss *stubs) shown(f clause.And, role core.Role, lang *core.Language) (string, error) {
	texts, err := ss.spelled(f, role, lang)
	if err != nil {
		return "", err
	}
	if len(texts) == 1 {
		return texts[0], nil
	}
	return "\n\t" + strings.Join(texts, "\n\t") + "\n", nil
}

// write writes st, saying the process of each line its comment names when
// ss is qualified, the clauses of the twins spelled by ss.
func (st *stub) write(b *strings.Builder, ss *stubs) error {
	role := "post"
	if st.guard {
		role = "guard"
	}
	fmt.Fprintf(b, "// %s is the %s atom\n//\n//\t%s\n//\n// and every %s atom written as it.", st.name, role, st.text, role)
	if st.body == "" && st.hasOthers() {
		fmt.Fprintf(b, " The %ss of its edges in the\n// formal twins:\n//\n", role)
		for _, c := range st.calls {
			for _, o := range c.p.others {
				where := c.at.String()
				if ss.qualified {
					where += " of " + c.p.name
				}
				texts, err := o.clause(c.at, st.guard, ss)
				if err != nil {
					return err
				}
				writeTwinClause(b, where+", "+o.lang+":", texts)
			}
		}
	} else {
		b.WriteString("\n")
	}
	fmt.Fprintf(b, "func %s(%s)", st.name, paramList(st.params))
	switch {
	case st.guard:
		b.WriteString(" bool")
	default:
		fmt.Fprintf(b, " (%s)", paramList(st.results))
	}
	if st.body != "" {
		fmt.Fprintf(b, " {\n\t%s\n}\n\n", st.body)
		return nil
	}
	fmt.Fprintf(b, " {\n\tpanic(%s)\n}\n\n", strconv.Quote("unimplemented: "+st.text))
	return nil
}

// writeTwinClause writes the comment line head, then the text of the one
// conjunct of a twin's clause on it, or of each of several on a line of
// its own below it, joined by no connective.
func writeTwinClause(b *strings.Builder, head string, texts []string) {
	if len(texts) == 1 {
		fmt.Fprintf(b, "//\t%s %s\n", head, texts[0])
		return
	}
	fmt.Fprintf(b, "//\t%s\n", head)
	for _, t := range texts {
		fmt.Fprintf(b, "//\t\t%s\n", t)
	}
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

// goText is the atom a, written in Go, as a Go expression: its text with
// each hole the name of the argument it reads, args the arguments of its
// function and names theirs.
func goText(a clause.Atom, args []clause.Term, names []string) string {
	var b strings.Builder
	for _, part := range a.Parts {
		switch part := part.(type) {
		case clause.Text:
			b.WriteString(string(part))
		case clause.Hole:
			b.WriteString(names[slices.IndexFunc(args, func(t clause.Term) bool { return reflect.DeepEqual(t, part.Term) })])
		}
	}
	return b.String()
}

// goPostValue is the value e of a post atom of the shape $x' == e, written
// in Go, as a Go expression; ok is false for an atom of another shape.
func goPostValue(a clause.Atom, args []clause.Term, names []string) (string, bool) {
	if len(a.Parts) < 2 {
		return "", false
	}
	h, ok := a.Parts[0].(clause.Hole)
	if !ok {
		return "", false
	}
	if f, ok := h.Term.(clause.Free); !ok || !f.Primed {
		return "", false
	}
	t, ok := a.Parts[1].(clause.Text)
	if !ok {
		return "", false
	}
	rest, ok := strings.CutPrefix(strings.TrimLeft(string(t), " "), "==")
	if !ok {
		return "", false
	}
	e := goText(clause.Atom{Parts: append([]clause.Part{clause.Text(rest)}, a.Parts[2:]...)}, args, names)
	return strings.TrimSpace(e), true
}

// clause is the guard, or else the post, of the edge of v at, as the glue
// of the twin spells it by ss: the text of each conjunct.
func (v version) clause(at site, guard bool, ss *stubs) ([]string, error) {
	if at.edge < 0 {
		return ss.spelled(v.d.InitPost, core.RolePost, v.d.Language)
	}
	e := v.d.Edges[at.edge]
	if guard {
		return ss.spelled(e.Guard, core.RoleGuard, v.d.Language)
	}
	return ss.spelled(e.Post, core.RolePost, v.d.Language)
}

// hasOthers says whether a process calling st has a formal twin in another
// language than Go.
func (st *stub) hasOthers() bool {
	for _, c := range st.calls {
		if len(c.p.others) > 0 {
			return true
		}
	}
	return false
}
