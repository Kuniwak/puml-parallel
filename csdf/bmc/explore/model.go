package explore

import (
	"bytes"
	"fmt"
	"io"
	"maps"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// Model is a diagram as the walk reads it: its clauses with each atom as a
// glue receives it, and its literals as values.
type Model struct {
	states      []string // its states, in the diagram's order
	init        string
	initPost    []formula
	initLine    int                 // the line the start edge was drawn at, 0 for none
	vars        map[string][]string // state -> its variables, in declaration order
	types       map[string]string   // state variable -> the name of its type
	edges       []edge
	out         map[string][]int // state -> the indices of the edges out of it, in order
	ends        []end
	atoms       []*atom                 // every atom, by its id
	lits        map[string]*value.Value // literal text -> its value
	families    map[string]*family      // map -> its family
	familyAt    map[string]*family      // local state -> its family
	seen        map[string]value.Seen   // local state -> what a clause sees of an instance there
	removed     map[string][]string     // pass -> the variables it removed (core.Diagram.Removed)
	independent core.Independence       // the independence a pass annotates (core.Diagram.Independent)
}

// formula is a conjunct of a clause: *atom, builtin or exists.
type formula interface{ isFormula() }

// atom is an atom: id numbers it in the model, wire is what a glue
// receives, function the environment function it denotes and args the terms
// its arguments stand for.
type atom struct {
	id       int
	wire     clause.AtomWire
	name     *value.Value // the name a cached side keeps its answers under
	function string
	args     []clause.Term
}

// builtin is a fact a tool states: op is the builtin's word without @,
// states the states of @at; for @inputs, function is the input function
// and inputs how many of args, from the first, are its inputs, the rest
// the received fields it gives (docs/NEXT_STATE_FUNCTIONS.md, Input
// functions).
type builtin struct {
	op       clause.Op
	args     []clause.Term
	states   []string
	function string
	inputs   int
}

// apply is an edge's post in next-state-func mode (clause.Apply), which
// the walk does not evaluate (checkApply): args, what it reads, the holes
// of its atom and the names its hints read before the step, and out the
// names its keys bind, which tell the labels of an emitted model (Edges).
type apply struct {
	args []clause.Term
	out  []clause.Term
}

// keepsArgs says whether holding b may keep its arguments past the call,
// so that they cannot be made in place: @inputs gives them to the side,
// and @frame to framed, whose keys escape as Go sees them.
func (b builtin) keepsArgs() bool { return b.op == clause.OpInputs || b.op == clause.OpFrame }

// ins are the inputs of an @inputs: the state before the step.
func (b builtin) ins() []clause.Term { return b.args[:b.inputs] }

// reads are the names the inputs of an @inputs read, each once.
func (b builtin) reads() []string {
	var out []string
	for _, v := range clause.FreeVarsOfTerms(b.ins()) {
		if !slices.Contains(out, v.Name) {
			out = append(out, v.Name)
		}
	}
	return out
}

// outs are the fields an @inputs gives, in the order its function gives
// them.
func (b builtin) outs() []clause.Term { return b.args[b.inputs:] }

// exists is ∃ over the values of typ, binding the bound index 0 in body.
// An any_value of x' over typ is the ∃ whose body says x' is its variable, with
// of the variable x': nil for an ∃ the clause writes.
type exists struct {
	typ  string
	body []formula
	of   clause.Term
}

func (*atom) isFormula()   {}
func (builtin) isFormula() {}
func (exists) isFormula()  {}
func (apply) isFormula()   {}

type edge struct {
	src, dst, channel string
	fields            []core.Field
	fieldTypes        []string // the type of each field, in order
	guard, post       []formula
	drawn             []core.Position
	event             string // the label, channel?x!y
	described         string // the edge as a message names it, made when it is loaded
}

// received are the fields e receives, in order.
func (e *edge) received() []string {
	var out []string
	for _, f := range e.fields {
		if !f.Send {
			out = append(out, f.Name)
		}
	}
	return out
}

// fieldType is the type of the field n of e.
func (e *edge) fieldType(n string) string {
	for i, f := range e.fields {
		if f.Name == n {
			return e.fieldTypes[i]
		}
	}
	return ""
}

// inputFunctions are the @inputs of e's guard, in its order.
func (e *edge) inputFunctions() []builtin {
	var out []builtin
	for _, c := range e.guard {
		if b, ok := c.(builtin); ok && b.op == clause.OpInputs {
			out = append(out, b)
		}
	}
	return out
}

// checkInputs refuses an @inputs of e giving a field e sends, which
// another process sends in the composition, so that restricting it would
// block a sync (docs/NEXT_STATE_FUNCTIONS.md, Input functions); one giving
// a name that is no field of the event; and one giving a field the inputs
// of an input function read, which it is asked per value of
// (csdfbmc/model.py, _check_inputs). Two giving one field are joined on it.
func checkInputs(e *edge) error {
	given := map[string]string{}
	for _, b := range e.inputFunctions() {
		for _, t := range b.outs() {
			if f, ok := t.(clause.Free); ok {
				given[f.Name] = b.function
			}
		}
	}
	for _, b := range e.inputFunctions() {
		var read []string
		for _, n := range b.reads() {
			if _, ok := given[n]; ok {
				read = append(read, n)
			}
		}
		if len(read) > 0 {
			slices.Sort(read)
			return fmt.Errorf("%s: the inputs of the input function %s read %s, which the input function %s gives; an input function is asked per value of the fields its inputs read",
				e.describe(), b.function, read[0], given[read[0]])
		}
	}
	for _, b := range e.inputFunctions() {
		for _, t := range b.outs() {
			f, ok := t.(clause.Free)
			if !ok || f.Primed {
				return fmt.Errorf("%s: the input function %s gives %s, which is no field of the event", e.describe(), b.function, show(t))
			}
			i := slices.IndexFunc(e.fields, func(x core.Field) bool { return x.Name == f.Name })
			if i >= 0 && e.fields[i].Send {
				return fmt.Errorf("%s: the input function %s gives the field %s of the channel %s, which another process sends; an input function gives only an input from the environment",
					e.describe(), b.function, f.Name, e.channel)
			}
			if i < 0 {
				return fmt.Errorf("%s: the input function %s gives %s, which is no field of the event", e.describe(), b.function, f.Name)
			}
		}
	}
	return nil
}

// describe is the edge as a message names it.
func (e *edge) describe() string { return e.described }

type end struct {
	src string
}

// Load reads a diagram as csdfpromote -format json prints it.
func Load(source io.Reader) (*Model, error) {
	data, err := io.ReadAll(source)
	if err != nil {
		return nil, fmt.Errorf("explore.Load: %w", err)
	}
	d, err := core.ReadDiagram(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("explore.Load: %w", err)
	}
	m, err := LoadDiagram(d)
	if err != nil {
		return nil, fmt.Errorf("explore.Load: %w", err)
	}
	return m, nil
}

// LoadDiagram is the model of the diagram d.
func LoadDiagram(d *core.Diagram) (*Model, error) {
	m, err := modelOf(d)
	if err != nil {
		return nil, fmt.Errorf("explore.LoadDiagram: %w", err)
	}
	return m, nil
}

func modelOf(d *core.Diagram) (*Model, error) {
	m := &Model{states: d.States, init: d.Init, vars: map[string][]string{}, types: map[string]string{}, out: map[string][]int{},
		lits: map[string]*value.Value{}, families: map[string]*family{}, familyAt: map[string]*family{}}
	for _, f := range d.Families {
		fam := familyOf(f)
		m.families[f.Map] = fam
		for _, s := range f.States {
			m.familyAt[s] = fam
		}
	}
	m.seen = seenByState(m.families)
	var err error
	if m.removed, err = d.Removed(); err != nil {
		return nil, err
	}
	if m.independent, err = d.Independent(); err != nil {
		return nil, err
	}
	for s, vs := range d.Vars {
		m.vars[s] = vs
	}
	for v, t := range d.Types {
		m.types[v] = t.String()
	}
	m.initLine = core.First(d.InitDrawn).Line
	if m.initPost, err = m.clause(d.InitPost); err != nil {
		return nil, fmt.Errorf("the start edge: %w", err)
	}
	for _, de := range d.Edges {
		e := edge{src: de.Src, dst: de.Dst, channel: de.Event.Channel, fields: de.Event.Fields, drawn: de.Drawn, event: de.Event.Label()}
		e.described = de.Described()
		for i := range de.Event.Fields {
			e.fieldTypes = append(e.fieldTypes, d.Channels[de.Event.Channel][i].String())
		}
		if e.guard, err = m.clause(de.Guard); err != nil {
			return nil, fmt.Errorf("%s: %w", e.describe(), err)
		}
		if e.post, err = m.clause(de.Post); err != nil {
			return nil, fmt.Errorf("%s: %w", e.describe(), err)
		}
		if err := checkInputs(&e); err != nil {
			return nil, err
		}
		m.out[e.src] = append(m.out[e.src], len(m.edges))
		m.edges = append(m.edges, e)
	}
	for _, de := range d.Ends {
		m.ends = append(m.ends, end{src: de.Src})
	}
	return m, nil
}

// clause is f as the walk reads it, its atoms numbered and its literals
// read.
func (m *Model) clause(f clause.And) ([]formula, error) {
	out := make([]formula, 0, len(f.Conjuncts))
	for _, c := range f.Conjuncts {
		switch c := c.(type) {
		case clause.Atom:
			w, args, err := clause.Wire(c)
			if err != nil {
				return nil, err
			}
			fn, err := clause.FunctionOf(c)
			if err != nil {
				return nil, err
			}
			if err := m.literals(args); err != nil {
				return nil, err
			}
			a := &atom{id: len(m.atoms), wire: w, name: value.String(atomName(w)), function: fn.Name, args: args}
			m.atoms = append(m.atoms, a)
			out = append(out, a)
		case clause.Builtin:
			if err := m.literals(c.Args); err != nil {
				return nil, err
			}
			out = append(out, builtin{op: c.Op, args: c.Args, states: c.States, function: c.Function, inputs: c.Inputs})
		case clause.Exists:
			body, err := m.clause(c.Body)
			if err != nil {
				return nil, err
			}
			out = append(out, exists{typ: c.Type, body: body})
		case clause.Apply:
			out = append(out, applyOf(c))
		case clause.AnyValue:
			out = append(out, exists{typ: c.Type, body: []formula{builtin{op: clause.OpEq, args: []clause.Term{c.Var, clause.Bound{Index: 0}}}}, of: c.Var})
		case clause.And:
			inner, err := m.clause(c)
			if err != nil {
				return nil, err
			}
			out = append(out, inner...)
		default:
			return nil, fmt.Errorf("%#v is no conjunct", c)
		}
	}
	return out, nil
}

// applyOf is a as the walk reads it: what it reads and what it binds.
func applyOf(a clause.Apply) apply {
	args := slices.Concat(a.Post.Args(), a.Unchanged)
	var out []clause.Term
	for _, o := range a.Out {
		out = append(out, o.Var)
	}
	for _, c := range a.Copies {
		args = append(args, c.From)
	}
	return apply{args: args, out: out}
}

// literals reads the value of each literal ts hold at any depth.
func (m *Model) literals(ts []clause.Term) error {
	for _, t := range ts {
		switch t := t.(type) {
		case clause.Lit:
			if _, ok := m.lits[t.Text]; ok {
				continue
			}
			v, err := value.FromLiteral(t)
			if err != nil {
				return err
			}
			m.lits[t.Text] = v
		case clause.Index:
			if err := m.literals([]clause.Term{t.Map, t.Key}); err != nil {
				return err
			}
		case clause.Field:
			if err := m.literals([]clause.Term{t.Of}); err != nil {
				return err
			}
		case clause.App:
			if err := m.literals(t.Args); err != nil {
				return err
			}
		}
	}
	return nil
}

// before is the values a clause reads before a step from the state sid
// holding vars: its variables, and the fields of the event, params.
func (m *Model) before(sid string, vars []*value.Value, params map[string]*value.Value) map[string]*value.Value {
	out := make(map[string]*value.Value, len(vars)+len(params))
	for i, n := range m.vars[sid] {
		out[n] = vars[i]
	}
	maps.Copy(out, params)
	return out
}

// stateBefore is the values of the variables of the state sid, vars, by
// name, in a map with room for extra values besides.
func (m *Model) stateBefore(sid string, vars []*value.Value, extra int) map[string]*value.Value {
	out := make(map[string]*value.Value, len(vars)+extra)
	for i, n := range m.vars[sid] {
		out[n] = vars[i]
	}
	return out
}

// Vars are the variables of the state sid, in declaration order: the
// order of the values Next takes and gives.
func (m *Model) Vars(sid string) []string { return slices.Clone(m.vars[sid]) }

// OutDsts are the destinations of the outgoing edges of the state sid, in
// the diagram's order: the edges Next numbers.
func (m *Model) OutDsts(sid string) []string {
	out := make([]string, len(m.out[sid]))
	for i, e := range m.out[sid] {
		out[i] = m.edges[e].dst
	}
	return out
}
