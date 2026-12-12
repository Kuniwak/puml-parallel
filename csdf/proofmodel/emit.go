package proofmodel

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/isabelle"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
)

// The theories, or modules, Emit writes a diagram's model in
// (docs/PROOF_MODEL.md, The model): ModelTheory that of the one diagram of
// an obligation, SpecTheory and ImplTheory those of the Spec and the Impl
// of a refinement.
const (
	ModelTheory = "Csdf_Diagram"
	SpecTheory  = "Csdf_Spec"
	ImplTheory  = "Csdf_Impl"
)

// Emit is the model of d with the checks data, in prover, by file name:
// the base library (Library) and the theory theory, one of ModelTheory,
// SpecTheory and ImplTheory, importing it and DEFS, the theories of the
// files defs names, in the order of their names. A diagram of another
// language, a prover of no proof glue and another theory are errors, and
// a shape Emit does not translate an *UntranslatedError.
func Emit(d *core.Diagram, theory string, data *checks.Data, prover Prover, defs []string) (map[string]string, error) {
	sp, ok := spellings[prover]
	if !ok {
		return nil, fmt.Errorf("proofmodel.Emit: no proof glue of %q", prover)
	}
	if theory != ModelTheory && theory != SpecTheory && theory != ImplTheory {
		return nil, fmt.Errorf("no model theory %q: give %s, %s or %s", theory, ModelTheory, SpecTheory, ImplTheory)
	}
	p, err := modelParts(d, data, prover, sp)
	if err != nil {
		return nil, err
	}
	files, err := Library(prover)
	if err != nil {
		return nil, err
	}
	imports := append([]string{sp.library}, sortedImports(defs, sp.ext)...)
	files[theory+sp.ext] = sp.file(theory, imports, p.env, p.init, p.trans, p.ends)
	return files, nil
}

// sortedImports are the theories of the files defs names, in the order of
// their names.
func sortedImports(defs []string, ext string) []string {
	var out []string
	for _, f := range slices.Sorted(slices.Values(defs)) {
		out = append(out, strings.TrimSuffix(f, ext))
	}
	return out
}

// spelling is how a prover writes the parts of a model; the rest of emit
// is the same for every prover.
type spelling struct {
	// ext is the extension of a theory's file, library the theory of the
	// base library of the model (csdf/proofmodel).
	ext, library string
	// file is the text of the model theory named theory: its imports, the
	// functions of the environment by their types, and the definitions of
	// the initial states, the transitions and the states an end edge
	// leaves.
	file func(theory string, imports, env []string, init, trans, ends string) string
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
	// ref is the definition name of the model theory theory applied to
	// the functions of the environment env, as an obligation reads it.
	ref func(theory, name string, env []string) string
	// obligation is the text of the theory ObligationTheory of the
	// theorems over the model theories theories, the functions of the
	// environment of the types env.
	obligation func(theories, env []string, theorems []theorem) string
	// build is the name and the text of the file building the obligation
	// with the base library, DEFS, the theories defs, and the model
	// theories theories.
	build func(defs, theories []string) (string, string)
}

// spellings are the spellings of the provers of a proof glue.
var spellings = map[Prover]spelling{ProverIsabelle: isabelleSpelling, ProverLean: leanSpelling}

var isabelleSpelling = spelling{
	ext:     ".thy",
	library: "Csdf_Model",
	file: func(theory string, imports, env []string, init, trans, ends string) string {
		var b strings.Builder
		b.WriteString("theory " + theory + "\n  imports " + strings.Join(imports, " ") + "\nbegin\n\n")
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
	ref: func(theory, name string, _ []string) string {
		if theory == ModelTheory {
			return name
		}
		return isabelleQualifier(theory) + "." + name
	},
	obligation: func(theories, env []string, theorems []theorem) string {
		var b strings.Builder
		b.WriteString("theory " + ObligationTheory + "\n  imports " + strings.Join(theories, " ") + "\nbegin\n\n")
		if len(theories) == 1 {
			b.WriteString("context csdf_diagram\n")
		} else {
			// The locale of a refinement: the locales of its models, of
			// the one environment, each by its qualifier.
			b.WriteString("locale csdf_refinement =")
			for i, m := range theories {
				if i > 0 {
					b.WriteString(" +")
				}
				b.WriteString(" " + isabelleQualifier(m) + ": " + m + ".csdf_diagram")
				for k := range env {
					b.WriteString(" " + envName(k))
				}
			}
			b.WriteString("\n")
		}
		b.WriteString("begin\n\n")
		for _, t := range theorems {
			b.WriteString("theorem " + t.name + ": \"" + strings.Join(append([]string{t.predicate}, t.args...), " ") + "\"\n  oops\n\n")
		}
		b.WriteString("end\n\nend\n")
		return b.String()
	},
	build: func(_, _ []string) (string, string) {
		return "ROOT", isabelle.Root(ObligationTheory, "HOL", ObligationTheory)
	},
}

var leanSpelling = spelling{
	ext:     ".lean",
	library: LeanModelModule,
	file: func(theory string, imports, env []string, init, trans, ends string) string {
		var b strings.Builder
		for _, m := range imports {
			b.WriteString("import " + m + "\n")
		}
		b.WriteString("\nset_option linter.style.nameCheck false\n\nnamespace " + theory + "\n\n")
		for k, t := range env {
			b.WriteString("variable (" + envName(k) + " : " + t + ")\n")
		}
		if len(env) > 0 {
			b.WriteString("\n")
		}
		b.WriteString("def csdf_init : Set csdf_state := " + leanFun("s", init) + "\n\n")
		b.WriteString("def csdf_trans : Set (csdf_state × csdf_event × csdf_state) := " + leanFun("(s, e, s')", trans) + "\n\n")
		b.WriteString("def csdf_ends : Set csdf_state := " + leanFun("s", ends) + "\n\n")
		b.WriteString("end " + theory + "\n")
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
	ref: func(theory, name string, env []string) string {
		if len(env) == 0 {
			return theory + "." + name
		}
		return "(" + strings.Join(append([]string{theory + "." + name}, env...), " ") + ")"
	},
	obligation: func(theories, env []string, theorems []theorem) string {
		var b strings.Builder
		for _, m := range theories {
			b.WriteString("import " + m + "\n")
		}
		b.WriteString("\nset_option linter.style.nameCheck false\n\nnamespace " + ObligationTheory + "\n\n")
		for k, t := range env {
			b.WriteString("variable (" + envName(k) + " : " + t + ")\n")
		}
		if len(env) > 0 {
			b.WriteString("\n")
		}
		for _, t := range theorems {
			b.WriteString("theorem " + t.name + " : " + strings.Join(append([]string{t.predicate}, t.args...), " ") + " := by\n  sorry\n\n")
		}
		b.WriteString("end " + ObligationTheory + "\n")
		return b.String()
	},
	build: func(defs, theories []string) (string, string) {
		roots := append(append(append([]string{LeanValueModule, LeanModelModule}, defs...), theories...), ObligationTheory)
		return "lakefile.toml", Lakefile(roots, false)
	},
}

// leanFun is the Lean function of the parameter param whose body is body,
// binding nothing when body is False, which reads no parameter, so Lean
// warns of no unused variable.
func leanFun(param, body string) string {
	if body == "False" {
		return "fun _ => False"
	}
	return "fun " + param + " => " + body
}

// isabelleQualifier is the qualifier an Isabelle obligation of a
// refinement names the locale of the model theory theory by: Spec of
// SpecTheory, Impl of ImplTheory.
func isabelleQualifier(theory string) string { return strings.TrimPrefix(theory, "Csdf_") }

// envName is the name of the k-th function of the environment, in the
// order of the checks data's functions.
func envName(k int) string { return "csdf_env_" + strconv.Itoa(k) }

// UntranslatedError is a shape of a diagram Emit does not translate yet,
// named by Shape.
type UntranslatedError struct{ Shape string }

func (e *UntranslatedError) Error() string {
	return "emit does not translate " + e.Shape + " yet (docs/PROOF_MODEL.md, Implementation order)"
}

// refused is the error of the shape, named.
func refused(shape string) error { return &UntranslatedError{Shape: shape} }

// model is what emit reads: the diagram, the checks data and how the
// prover spells.
type model struct {
	d     *core.Diagram
	data  *checks.Data
	sp    spelling
	env   map[string]int
	arity []int
}

// parts are the definitions of a model: the texts of its initial states,
// its transitions and the states an end edge leaves, and the types of the
// functions of its environment, in their order.
type parts struct {
	init, trans, ends string
	env               []string
}

// modelParts are the definitions of the model of d, a diagram of prover,
// with data, spelt by sp. A shape it does not translate is refused by name.
func modelParts(d *core.Diagram, data *checks.Data, prover Prover, sp spelling) (parts, error) {
	if d.Language == nil || d.Language.Name != string(prover) {
		return parts{}, fmt.Errorf("the diagram is not written in %s", prover)
	}
	switch {
	case d.PostMode != core.PostModePredicate:
		return parts{}, refused("the post mode " + d.PostMode.String())
	case len(d.Families) > 0:
		return parts{}, refused("a promoted diagram")
	case len(d.Assumes) > 0:
		return parts{}, refused("an assume note")
	case len(data.Ghosts) > 0:
		return parts{}, refused("a ghost")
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
		return parts{}, err
	}
	var edges []string
	for _, e := range d.Edges {
		t, err := m.edge(e)
		if err != nil {
			return parts{}, err
		}
		edges = append(edges, t)
	}
	ends, err := m.ends()
	if err != nil {
		return parts{}, err
	}
	env := make([]string, len(m.arity))
	for k, n := range m.arity {
		env[k] = sp.envType(n)
	}
	return parts{init: init, trans: m.or(edges), ends: ends, env: env}, nil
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

// construct names a conjunct that is not an atom, by its kind in the
// diagram's JSON (core.FormulaKind), as every proof glue reads it.
func construct(c clause.Formula) string {
	switch c := c.(type) {
	case clause.Builtin:
		return "the builtin " + string(c.Op)
	case clause.Exists:
		return "an ∃"
	}
	return "the construct " + core.FormulaKind(c)
}

// atom is the formula of a, as its wire form writes it (clause.Wire):
// its text with each hole the value of the term it reads, the call of a
// function of the environment.
func (m *model) atom(sc scope, a clause.Atom) (string, error) {
	fn, err := clause.FunctionOf(a)
	if err != nil {
		return "", err
	}
	args := make([]string, len(fn.Args))
	for i, t := range fn.Args {
		f, ok := t.(clause.Free)
		if !ok {
			return "", refused("the term " + core.TermKind(t))
		}
		r, err := m.ref(sc, f)
		if err != nil {
			return "", err
		}
		args[i] = "(" + r + ")"
	}
	if k, ok := m.env[fn.Name]; ok {
		return "(" + strings.Join(append([]string{envName(k)}, args...), " ") + ")", nil
	}
	w, _, err := clause.Wire(a)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString(w.Text[0])
	for i, piece := range w.Text[1:] {
		b.WriteString(args[w.Holes[i]])
		b.WriteString(piece)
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
