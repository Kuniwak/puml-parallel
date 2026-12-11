package proverglue

import (
	"fmt"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyprotocol"
	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyvalue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
	"github.com/Kuniwak/puml-parallel/v14/csdf/proofmodel"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
)

// ModelTheory is the name of the theory, or module, emit writes the
// diagram's model in (docs/PROOF_MODEL.md, The model).
const ModelTheory = "Csdf_Diagram"

// emit answers the model theory of the diagram with the checks data
// (docs/PROOF_MODEL.md, What a proof glue receives), beside the base
// library it is written in; a diagram of another language, or a shape
// emitModel does not translate, is an error answered.
func (g *Glue) emit(r *pyvalue.Object) (*pyvalue.Object, error) {
	diagram, err := pyprotocol.Field(r, "diagram")
	if err != nil {
		return nil, err
	}
	data, err := pyprotocol.Field(r, "checks")
	if err != nil {
		return nil, err
	}
	files, err := g.emitted(pyvalue.Dumps(diagram), pyvalue.Dumps(data))
	if err != nil {
		return pyvalue.Obj("error", err.Error()), nil
	}
	answer := &pyvalue.Object{}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		answer.Set(name, files[name])
	}
	return pyvalue.Obj("files", answer), nil
}

// emitted is the files emit answers of the diagram and the checks data,
// each as JSON.
func (g *Glue) emitted(diagram, data string) (map[string]string, error) {
	d, err := core.ReadDiagram(strings.NewReader(diagram))
	if err != nil {
		return nil, err
	}
	if d.Language == nil || d.Language.Name != string(g.prover) {
		return nil, fmt.Errorf("the diagram is not written in %s", g.prover)
	}
	c, err := checks.ReadData(strings.NewReader(data))
	if err != nil {
		return nil, err
	}
	sp := spellings[g.prover]
	imports := []string{sp.library}
	for _, name := range slices.Sorted(maps.Keys(g.files)) {
		imports = append(imports, strings.TrimSuffix(name, path.Ext(name)))
	}
	text, err := emitModel(d, c, sp, imports)
	if err != nil {
		return nil, err
	}
	files, err := proofmodel.Library(g.prover)
	if err != nil {
		return nil, err
	}
	files[ModelTheory+sp.ext] = text
	return files, nil
}

// spelling is how a prover writes the parts of a model; the rest of emit
// is the same for every prover.
type spelling struct {
	// ext is the extension of a theory's file, library the theory of the
	// base library of the model (csdf/proofmodel).
	ext, library string
	// file is the text of the model theory: its imports, the functions of
	// the environment by their types, and the definitions of the initial
	// states, the transitions and the states an end edge leaves.
	file func(imports, env []string, init, trans, ends string) string
	// str is a string literal; control, vars and ghosts of a state named
	// s; event the event of a channel and its fields; tau the event tau.
	str      func(string) string
	control  func(s string) string
	length   func(s string, n int) string
	nth      func(s string, i int) string
	noGhosts func(s string) string
	event    func(channel string, fields []string) string
	tau      string
	// envType is the type of a function of the environment of n
	// arguments; in, membership of a set; exists, a value bound in a set.
	envType func(n int) string
	in      func(x, set string) string
	exists  func(x, set, body string) string
	and     string
	or      string
	falsity string
}

// spellings are the spellings of the provers of a proof glue.
var spellings = map[target.Name]spelling{target.NameIsabelle: isabelleSpelling, target.NameLean: leanSpelling}

var isabelleSpelling = spelling{
	ext:     ".thy",
	library: "Csdf_Model",
	file: func(imports, env []string, init, trans, ends string) string {
		var b strings.Builder
		b.WriteString("theory " + ModelTheory + "\n  imports " + strings.Join(imports, " ") + "\nbegin\n\n")
		b.WriteString("locale csdf_diagram")
		for k, t := range env {
			if k == 0 {
				b.WriteString(" =\n  fixes ")
			} else {
				b.WriteString("\n    and ")
			}
			b.WriteString(envName(k) + " :: \"" + t + "\"")
		}
		b.WriteString("\nbegin\n\n")
		b.WriteString("definition csdf_init :: \"csdf_state set\" where\n  \"csdf_init = {s. " + init + "}\"\n\n")
		b.WriteString("definition csdf_trans :: \"(csdf_state \\<times> csdf_event \\<times> csdf_state) set\" where\n  \"csdf_trans = {(s, e, s'). " + trans + "}\"\n\n")
		b.WriteString("definition csdf_ends :: \"csdf_state set\" where\n  \"csdf_ends = {s. " + ends + "}\"\n\n")
		b.WriteString("end\n\nend\n")
		return b.String()
	},
	str:      func(s string) string { return "''" + s + "''" },
	control:  func(s string) string { return "csdf_control " + s },
	length:   func(s string, n int) string { return "length (csdf_vars " + s + ") = " + strconv.Itoa(n) },
	nth:      func(s string, i int) string { return "csdf_vars " + s + " ! " + strconv.Itoa(i) },
	noGhosts: func(s string) string { return "csdf_ghosts " + s + " = []" },
	event: func(c string, fs []string) string {
		return "Csdf_Event ''" + c + "'' [" + strings.Join(fs, ", ") + "]"
	},
	tau:     "Csdf_Tau",
	envType: func(n int) string { return strings.Repeat("val \\<Rightarrow> ", n) + "bool" },
	in:      func(x, set string) string { return x + " \\<in> " + set },
	exists:  func(x, set, body string) string { return "(\\<exists>" + x + "\\<in>" + set + ". " + body + ")" },
	and:     " \\<and> ",
	or:      " \\<or> ",
	falsity: "False",
}

var leanSpelling = spelling{
	ext:     ".lean",
	library: "CsdfModel",
	file: func(imports, env []string, init, trans, ends string) string {
		var b strings.Builder
		for _, m := range imports {
			b.WriteString("import " + m + "\n")
		}
		b.WriteString("\nset_option linter.style.nameCheck false\n\nnamespace " + ModelTheory + "\n\n")
		for k, t := range env {
			b.WriteString("variable (" + envName(k) + " : " + t + ")\n")
		}
		if len(env) > 0 {
			b.WriteString("\n")
		}
		b.WriteString("def csdf_init : Set csdf_state := fun s => " + init + "\n\n")
		b.WriteString("def csdf_trans : Set (csdf_state × csdf_event × csdf_state) := fun (s, e, s') => " + trans + "\n\n")
		b.WriteString("def csdf_ends : Set csdf_state := fun s => " + ends + "\n\n")
		b.WriteString("end " + ModelTheory + "\n")
		return b.String()
	},
	str:      strconv.Quote,
	control:  func(s string) string { return s + ".csdf_control" },
	length:   func(s string, n int) string { return s + ".csdf_vars.length = " + strconv.Itoa(n) },
	nth:      func(s string, i int) string { return s + ".csdf_vars[" + strconv.Itoa(i) + "]!" },
	noGhosts: func(s string) string { return s + ".csdf_ghosts = []" },
	event: func(c string, fs []string) string {
		return "csdf_event.Csdf_Event " + strconv.Quote(c) + " [" + strings.Join(fs, ", ") + "]"
	},
	tau:     "csdf_event.Csdf_Tau",
	envType: func(n int) string { return strings.Repeat("Val → ", n) + "Prop" },
	in:      func(x, set string) string { return x + " ∈ " + set },
	exists:  func(x, set, body string) string { return "(∃ " + x + " ∈ " + set + ", " + body + ")" },
	and:     " ∧ ",
	or:      " ∨ ",
	falsity: "False",
}

// envName is the name of the k-th function of the environment, in the
// order of the checks data's functions.
func envName(k int) string { return "csdf_env_" + strconv.Itoa(k) }

// refused is the error of a shape emit does not translate yet, named.
func refused(shape string) error {
	return fmt.Errorf("emit does not translate %s yet (docs/PROOF_MODEL.md, Implementation order)", shape)
}

// model is what emit reads: the diagram, the checks data and how the
// prover spells.
type model struct {
	d     *core.Diagram
	data  *checks.Data
	sp    spelling
	env   map[string]int
	arity []int
}

// emitModel is the text of the model theory of d with data, spelt by sp,
// importing imports. A shape it does not translate is refused by name.
func emitModel(d *core.Diagram, data *checks.Data, sp spelling, imports []string) (string, error) {
	switch {
	case d.PostMode != core.PostModePredicate:
		return "", refused("the post mode " + d.PostMode.String())
	case len(d.Families) > 0:
		return "", refused("a promoted diagram")
	case len(d.Assumes) > 0:
		return "", refused("an assume note")
	case len(data.Ghosts) > 0:
		return "", refused("a ghost")
	}
	m := &model{d: d, data: data, sp: sp, env: map[string]int{}}
	names := make([]string, 0, len(data.Environment))
	for f := range data.Environment {
		names = append(names, f)
	}
	slices.Sort(names)
	for k, f := range names {
		m.env[f] = k
		m.arity = append(m.arity, strings.Count(f, clause.HoleMark))
	}
	init, err := m.init()
	if err != nil {
		return "", err
	}
	var edges []string
	for _, e := range d.Edges {
		t, err := m.edge(e)
		if err != nil {
			return "", err
		}
		edges = append(edges, t)
	}
	ends, err := m.ends()
	if err != nil {
		return "", err
	}
	env := make([]string, len(m.arity))
	for k, n := range m.arity {
		env[k] = sp.envType(n)
	}
	return sp.file(imports, env, init, m.or(edges), ends), nil
}

func (m *model) and(parts []string) string { return strings.Join(parts, m.sp.and) }

func (m *model) or(parts []string) string {
	if len(parts) == 0 {
		return m.sp.falsity
	}
	wrapped := make([]string, len(parts))
	for i, p := range parts {
		wrapped[i] = "(" + p + ")"
	}
	return strings.Join(wrapped, m.sp.or)
}

// name is the string literal of a name of the diagram, refused when the
// prover's literal could not hold it alike in every prover.
func (m *model) name(n string) (string, error) {
	for _, r := range n {
		if r < 0x20 || r > 0x7e || r == '\'' || r == '"' || r == '\\' {
			return "", refused(fmt.Sprintf("the name %q", n))
		}
	}
	return m.sp.str(n), nil
}

// typeSet is the set of values of the type t: the DEFS name the checks
// data gives it.
func (m *model) typeSet(t types.Type) (string, error) {
	if t.IsMap() {
		return "", refused("the map type " + t.String())
	}
	set, ok := m.data.Types[t.Name()]
	if !ok {
		return "", fmt.Errorf("the checks data gives no type %s", t.Name())
	}
	return set, nil
}

// at is what a state named s holds at the control state c: c, its
// variables of their types, and no ghost.
func (m *model) at(s, c string) ([]string, error) {
	lit, err := m.name(c)
	if err != nil {
		return nil, err
	}
	vars := m.d.Vars[c]
	out := []string{m.sp.control(s) + " = " + lit, m.sp.length(s, len(vars)), m.sp.noGhosts(s)}
	for i, v := range vars {
		set, err := m.typeSet(m.d.Types[v])
		if err != nil {
			return nil, err
		}
		out = append(out, m.sp.in(m.sp.nth(s, i), set))
	}
	return out, nil
}

// scope is what the free variables of a clause read: the variables before
// the step at the state pre, those after it at post, and the fields bound.
type scope struct {
	pre, post string
	fields    map[string]string
	// before and after name the states read before and after the step.
	before, after string
}

func (m *model) ref(sc scope, f clause.Free) (string, error) {
	state, s := sc.pre, sc.before
	if f.Primed {
		state, s = sc.post, sc.after
	} else if b, ok := sc.fields[f.Name]; ok {
		return b, nil
	}
	if state != "" {
		if i := slices.Index(m.d.Vars[state], f.Name); i >= 0 {
			return m.sp.nth(s, i), nil
		}
	}
	if f.Primed {
		return "", fmt.Errorf("the variable %s' is not held after the step", f.Name)
	}
	return "", fmt.Errorf("the variable %s is not held before the step", f.Name)
}

// clauses is the formula of the conjuncts of f.
func (m *model) clauses(sc scope, f clause.And) ([]string, error) {
	var out []string
	for _, c := range f.Conjuncts {
		a, ok := c.(clause.Atom)
		if !ok {
			return nil, refused(construct(c))
		}
		t, err := m.atom(sc, a)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, nil
}

// construct names a conjunct that is not an atom.
func construct(c clause.Formula) string {
	switch c := c.(type) {
	case clause.Builtin:
		return "the builtin " + string(c.Op)
	case clause.Exists:
		return "an ∃"
	}
	return fmt.Sprintf("the construct %T", c)
}

func (m *model) atom(sc scope, a clause.Atom) (string, error) {
	fn, err := clause.FunctionOf(a)
	if err != nil {
		return "", err
	}
	var holes []string
	for _, t := range fn.Args {
		f, ok := t.(clause.Free)
		if !ok {
			return "", refused(fmt.Sprintf("the term %T", t))
		}
		r, err := m.ref(sc, f)
		if err != nil {
			return "", err
		}
		holes = append(holes, "("+r+")")
	}
	if k, ok := m.env[fn.Name]; ok {
		return "(" + strings.Join(append([]string{envName(k)}, holes...), " ") + ")", nil
	}
	var b strings.Builder
	h := 0
	for _, p := range a.Parts {
		switch p := p.(type) {
		case clause.Text:
			b.WriteString(string(p))
		case clause.Hole:
			b.WriteString(holes[h])
			h++
		}
	}
	return "(" + b.String() + ")", nil
}

func (m *model) init() (string, error) {
	parts, err := m.at("s", m.d.Init)
	if err != nil {
		return "", err
	}
	post, err := m.clauses(scope{post: m.d.Init, after: "s"}, m.d.InitPost)
	if err != nil {
		return "", err
	}
	return m.and(append(parts, post...)), nil
}

func (m *model) edge(e core.Edge) (string, error) {
	pre, err := m.at("s", e.Src)
	if err != nil {
		return "", err
	}
	post, err := m.at("s'", e.Dst)
	if err != nil {
		return "", err
	}
	sc := scope{pre: e.Src, post: e.Dst, fields: map[string]string{}, before: "s", after: "s'"}
	event := m.sp.tau
	type binder struct{ name, set string }
	var binders []binder
	if e.Event.Channel != core.Tau {
		if _, err := m.name(e.Event.Channel); err != nil {
			return "", err
		}
		ts := m.d.Channels[e.Event.Channel]
		values := make([]string, len(e.Event.Fields))
		for i, f := range e.Event.Fields {
			if f.Send {
				r, err := m.ref(scope{pre: e.Src, before: "s"}, clause.Free{Name: f.Name})
				if err != nil {
					return "", err
				}
				values[i] = r
				continue
			}
			if i >= len(ts) {
				return "", fmt.Errorf("the channel %s declares no type of its field %d", e.Event.Channel, i+1)
			}
			set, err := m.typeSet(ts[i])
			if err != nil {
				return "", err
			}
			b := "csdf_f_" + strconv.Itoa(i)
			sc.fields[f.Name] = b
			values[i] = b
			binders = append(binders, binder{b, set})
		}
		event = m.sp.event(e.Event.Channel, values)
	}
	guard, err := m.clauses(sc, e.Guard)
	if err != nil {
		return "", err
	}
	effect, err := m.clauses(sc, e.Post)
	if err != nil {
		return "", err
	}
	body := m.and(append(append([]string{"e = " + event}, guard...), effect...))
	for i := len(binders) - 1; i >= 0; i-- {
		body = m.sp.exists(binders[i].name, binders[i].set, body)
	}
	return m.and(append(append(pre, post...), body)), nil
}

func (m *model) ends() (string, error) {
	var parts []string
	for _, e := range m.d.Ends {
		lit, err := m.name(e.Src)
		if err != nil {
			return "", err
		}
		parts = append(parts, m.sp.control("s")+" = "+lit)
	}
	return m.or(parts), nil
}
