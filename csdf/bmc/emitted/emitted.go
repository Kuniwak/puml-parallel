// Package emitted is the runtime of an emitted model whose transitions
// are code (docs/COMPILED_MODEL.md, The generated package): the generated
// package writes each edge's guard and post as a Go function of the
// values of a step, and New assembles the parts of a model.Model of them
// and of the checks module, so that what every model does alike (taking
// the values of a step from its sources, the event as taken, the ghosts,
// the invariants, the witness beyond a sample and the environment) is
// written once, here, and not in each generated package.
package emitted

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/builtins"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/symmetry"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

// Step is the guard and the post of an edge written as code: of the
// values of the variables of its source, vars, in declaration order, and
// of the fields of its event, fields, in order, nil when the guard does
// not hold, and otherwise the values of the variables of its target the
// post allows, in declaration order, for each tuple of the names the step
// leaves to choice, chosen (Edge.Chosen). The start edge's has no
// variable and no field.
type Step func(c Calls, vars, fields []*value.Value, chosen [][]*value.Value) ([][]*value.Value, error)

// Edge is an edge of a diagram written as code: its source, target and
// channel; how a message names it (core.Edge.Described); the fields of
// its event, in order; those it receives, in order, with their types,
// which the inputter gives; the variables of its target its post leaves
// open, in declaration order, with their types, which the chooser gives;
// the input functions of its guard, which give the inputter those of its
// received fields they give; its Step; its Guard, the values of whose
// leaves a step taken carries (model.Labelled); and Label, what a driver
// reads of it (model.Labels). A field it sends is the variable of its
// source of the field's name.
type Edge struct {
	Src, Dst, Channel string
	Described         string
	Fields            []model.Field
	Received          []model.Typed
	Chosen            []model.Typed
	Given             []Given
	Step              Step
	Guard             Guard
	Label             model.Edge
}

// Guard is the values of the leaves of the guard of an edge out of a state
// of the values vars, of an event of the values fields: per conjunct of
// the guard in order, the value of each of its leaves in the order of
// guardtree.LeafPaths, nil of a leaf the guard does not evaluate: a
// conjunct after a false one, a leaf || or && short-circuits past.
type Guard func(c Calls, vars, fields []*value.Value) ([][]*bool, error)

// Given is an input function of the guard of an edge (CSDF-INPUTS):
// Fields, the places among the edge's received fields of those it gives,
// in the order it gives them, and Valuations, the valuations it returns
// of the values of the variables of the edge's source, vars, and of the
// fields of its event, fields, of which those it gives are nil, each
// instance in them as the function sees it (Calls.Seen). Its guard tests
// them again (Calls.Gives), as a source other than the model's own gives
// any value.
type Given struct {
	Fields     []int
	Valuations func(c Calls, vars, fields []*value.Value) ([][]*value.Value, error)
}

// Gives says whether fields are among the valuations the input function
// fn returns of ins, the values of its inputs, which it sees as Seen
// gives them: a conjunct @inputs of a guard (builtins.InputsHold).
func (c Calls) Gives(fn func(ins []*value.Value) ([][]*value.Value, error), ins, fields []*value.Value) (bool, error) {
	valuations, err := c.Valuations(fn, ins)
	if err != nil {
		return false, err
	}
	return builtins.InputsHold(valuations, fields), nil
}

// Valuations are the valuations the input function fn returns of ins,
// which it sees as Seen gives them, each instance in them held as the
// map of its fields, as a state holds it.
func (c Calls) Valuations(fn func(ins []*value.Value) ([][]*value.Value, error), ins []*value.Value) ([][]*value.Value, error) {
	valuations, err := fn(c.Seen(ins))
	if err != nil || c.seen == nil {
		return valuations, err
	}
	out := make([][]*value.Value, len(valuations))
	for i, v := range valuations {
		out[i] = make([]*value.Value, len(v))
		for j, x := range v {
			out[i][j] = value.ForgetViews(x)
		}
	}
	return out, nil
}

// Diagram is a diagram written as code: its control states, the
// variables of each and the type of each field of each channel
// (model.Schema); its start state, the variables of the start state its
// start post leaves open, and the start post, a Step; its edges, by
// index; the control states with an end edge; the variables each pass
// over it removed (model.Labels); and what a clause sees of an instance
// at each local state of its families of promotion, nil of none
// (value.Seen), and, by each such state, what each state of its family
// observes (builtins.Observed), nil of none; and the maps whose instances
// move independently, as a
// pass annotated it (core.Independence), nil of none; and what renaming a
// state reads, as the pass csdfirbmcshrink -symmetry annotated it (core.Symmetry), nil of
// none.
type Diagram struct {
	States      []string
	Vars        map[string][]model.Typed
	Channels    map[string][]string
	Init        string
	InitChosen  []model.Typed
	Initial     Step
	Edges       []Edge
	Ends        []string
	Removed     map[string][]string
	Seen        map[string]value.Seen
	Observed    map[string]builtins.Observed
	Independent core.Independence
	Symmetry    *core.Symmetry
}

// Calls are what the code of a step calls beyond the definitions: the
// functions of the environment the checks module declares, and what a
// clause sees of an instance (Seen) and reads of its fields (Field).
type Calls struct {
	module   checks.Module
	seen     map[string]value.Seen
	observed map[string]builtins.Observed
	count    Count
}

// Conjunct tells a conjunct of the guard evaluated (Count).
func (c Calls) Conjunct() { c.count.Conjunct() }

// Held tells the guard held (Count).
func (c Calls) Held() { c.count.Held() }

// Checked tells a valuation after the step checked against the post
// (Count).
func (c Calls) Checked() { c.count.Checked() }

// Seen are vs as the definitions see them: each instance of a family of
// promotion as value.Visible gives it; vs themselves of a diagram of no
// family.
func (c Calls) Seen(vs []*value.Value) []*value.Value {
	if c.seen == nil {
		return vs
	}
	out := make([]*value.Value, len(vs))
	for i, v := range vs {
		out[i] = value.Visible(v, c.seen)
	}
	return out
}

// Field is the field name of r as the walk reads it (builtins.Field), of
// what the family of r's state observes, missing (ok false) when another
// state of its family observes it.
func (c Calls) Field(r *value.Value, name string) (*value.Value, bool, error) {
	var family builtins.Observed
	if r.Kind() == value.KindRec {
		family = c.observed[r.State()]
	}
	return builtins.Field(r, name, family)
}

// ErrMissing is a read by the inputs of an input function of what is
// missing, an entry a map has not or a field an instance does not hold
// at its state: it violates the function's precondition, the result
// unspecified. A test or a value of a post reading it does not hold,
// giving no successor.
var ErrMissing = errors.New("it reads an entry its map does not have or a field its instance does not hold at its state")

// Decide is the truth of the function of the environment fn of args, as
// the checks module's ENVIRONMENT gives it.
func (c Calls) Decide(fn string, args ...*value.Value) (bool, error) {
	args = c.Seen(args)
	t, err := c.module.Decide(fn, args)
	if err != nil {
		return false, err
	}
	return *t, nil
}

// emittedModel is the model of a Diagram and its checks module.
type emittedModel struct {
	d       Diagram
	calls   Calls
	id      string
	out     map[string][]int // control state -> the indices of the edges out of it, in order
	sent    [][]int          // edge -> per field, the place of the variable of its source it sends, -1 for one received
	ends    map[string]bool
	updated map[string]bool // channel -> whether a ghost is updated by it
	tally   tally           // what counts its steps (--stats)
}

// SentFieldError is an edge of a diagram, Edge, Src --> Dst, sending the
// field Field, which names no variable of its source: a diagram emit did
// not write (compile.ShapeError).
type SentFieldError struct {
	Edge     int
	Src, Dst string
	Field    string
}

func (e *SentFieldError) Error() string {
	return fmt.Sprintf("emitted.New: the edge %d, %s --> %s, sends %s, which is no variable of %s", e.Edge, e.Src, e.Dst, e.Field, e.Src)
}

// New is the model of the diagram d, of the checks module and of the
// identity id. The generated package calls it of what emit wrote and
// checked, the checks module checked by checks.Data.Module; a field an
// edge sends naming no variable of its source is a diagram emit did not
// write, refused by a SentFieldError.
func New(d Diagram, module checks.Module, id string) (model.Model, error) {
	m := &emittedModel{d: d, calls: Calls{module: module, seen: d.Seen, observed: d.Observed, count: noStep{}}, tally: noTally, id: id, out: map[string][]int{}, ends: map[string]bool{}, updated: map[string]bool{}}
	for i, e := range d.Edges {
		m.out[e.Src] = append(m.out[e.Src], i)
		sent := make([]int, len(e.Fields))
		for j, f := range e.Fields {
			sent[j] = -1
			if !f.Send {
				continue
			}
			sent[j] = slices.IndexFunc(d.Vars[e.Src], func(v model.Typed) bool { return v.Name == f.Name })
			if sent[j] < 0 {
				return nil, &SentFieldError{Edge: i, Src: e.Src, Dst: e.Dst, Field: f.Name}
			}
		}
		m.sent = append(m.sent, sent)
	}
	for _, s := range d.Ends {
		m.ends[s] = true
	}
	for _, g := range module.Ghosts {
		for ev := range g.Updates {
			m.updated[ev] = true
		}
	}
	return m, nil
}

func (m *emittedModel) Identity() string { return m.id }

func (m *emittedModel) Schema() model.Schema {
	chosen := make([][]model.Typed, len(m.d.Edges))
	for i, e := range m.d.Edges {
		chosen[i] = e.Chosen
	}
	return model.Schema{States: m.d.States, Vars: m.d.Vars, Channels: m.d.Channels, Ghosts: m.calls.module.GhostNames(), Chosen: chosen}
}

func (m *emittedModel) Values(_ context.Context, typ string) ([]*value.Value, error) {
	return m.values(typ, false)
}

// values are the values of typ, wide with those beyond its sample.
func (m *emittedModel) values(typ string, wide bool) ([]*value.Value, error) {
	vs, err := m.calls.module.Values(typ, wide)
	if errors.Is(err, checks.ErrNotListed) {
		return nil, fmt.Errorf("emitted.Values: %w: %w", model.ErrUnbounded, err)
	}
	if err != nil {
		return nil, fmt.Errorf("emitted.Values: %w", err)
	}
	return vs, nil
}

func (m *emittedModel) Initial(ctx context.Context) ([]model.State, error) {
	chosen, err := model.Tuples(ctx, m.Values, m.d.InitChosen)
	if err != nil {
		return nil, fmt.Errorf("emitted.Initial: %w", err)
	}
	afters, err := m.d.Initial(m.calls, nil, nil, chosen)
	if err != nil {
		return nil, fmt.Errorf("emitted.Initial: the start edge: %w", err)
	}
	ghosts := make([]*value.Value, len(m.calls.module.Ghosts))
	for i, g := range m.calls.module.Ghosts {
		ghosts[i] = g.Initial
	}
	var out []model.State
	for _, a := range distinct(afters) {
		out = append(out, model.State{Control: m.d.Init, Values: a, Ghosts: slices.Clone(ghosts)})
	}
	return out, nil
}

func (m *emittedModel) Inputs(ctx context.Context, s model.State, channel string) ([][]*value.Value, error) {
	return m.inputs(ctx, s, channel, false)
}

// inputs are the tuples of the fields the edges out of s on channel
// receive, of each edge in order, each tuple once (edgeInputs); none of no
// such edge.
func (m *emittedModel) inputs(ctx context.Context, s model.State, channel string, wide bool) ([][]*value.Value, error) {
	var out [][]*value.Value
	for _, i := range m.out[s.Control] {
		if e := &m.d.Edges[i]; e.Channel == channel {
			tuples, err := m.edgeInputs(ctx, s, i, wide)
			if err != nil {
				return nil, err
			}
			out = append(out, tuples...)
		}
	}
	return distinct(out), nil
}

// edgeInputs are the tuples of the fields the edge i receives at s: the
// product of the values of the types of those no input function gives,
// wide with those beyond their samples, then per input function in
// order, each tuple with each valuation it returns of the tuple, kept
// where it agrees with a value another gave.
func (m *emittedModel) edgeInputs(ctx context.Context, s model.State, i int, wide bool) ([][]*value.Value, error) {
	e := &m.d.Edges[i]
	given := make([]bool, len(e.Received))
	for _, g := range e.Given {
		for _, f := range g.Fields {
			given[f] = true
		}
	}
	var open []model.Typed
	for j, r := range e.Received {
		if !given[j] {
			open = append(open, r)
		}
	}
	drawn, err := model.Tuples(ctx, func(_ context.Context, typ string) ([]*value.Value, error) { return m.values(typ, wide) }, open)
	if err != nil {
		return nil, err
	}
	tuples := make([][]*value.Value, len(drawn))
	for k, d := range drawn {
		tuples[k] = make([]*value.Value, len(e.Received))
		next := 0
		for j := range e.Received {
			if !given[j] {
				tuples[k][j] = d[next]
				next++
			}
		}
	}
	for _, g := range e.Given {
		var joined [][]*value.Value
		for _, t := range tuples {
			valuations, err := g.Valuations(m.calls, s.Values, m.fields(i, s.Values, t))
			if err != nil {
				return nil, fmt.Errorf("the inputs of the edge %d, %s --> %s: %w", i, e.Src, e.Dst, err)
			}
			for _, v := range valuations {
				if len(v) != len(g.Fields) {
					return nil, fmt.Errorf("the inputs of the edge %d, %s --> %s: an input function gives %d fields, but returns %d values", i, e.Src, e.Dst, len(g.Fields), len(v))
				}
				if u, ok := agreed(t, g.Fields, v); ok {
					joined = append(joined, u)
				}
			}
		}
		tuples = joined
	}
	return tuples, nil
}

// agreed is t with the value of each place of at the one of vs, and
// whether each agrees with the value t holds there, if any.
func agreed(t []*value.Value, at []int, vs []*value.Value) ([]*value.Value, bool) {
	out := slices.Clone(t)
	for k, j := range at {
		if out[j] != nil && !value.Equal(out[j], vs[k]) {
			return nil, false
		}
		out[j] = vs[k]
	}
	return out, true
}

func (m *emittedModel) LabelledTransitions(ctx context.Context, s model.State, src model.Sources) ([]model.Labelled, error) {
	if s.Control == model.Tick {
		return nil, nil
	}
	var out []model.Labelled
	for _, i := range m.out[s.Control] {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		ls, err := m.steps(ctx, s, i, src, m.tally)
		if err != nil {
			return nil, fmt.Errorf("emitted.LabelledTransitions: %w", err)
		}
		out = append(out, ls...)
	}
	if m.ends[s.Control] {
		out = append(out, model.Labelled{Transition: model.Transition{Event: model.Tick, Next: model.Terminated}, Edge: -1})
	}
	return out, nil
}

// steps are the pairs of the edge i out of s, of the values src gives,
// counted by t.
func (m *emittedModel) steps(ctx context.Context, s model.State, i int, src model.Sources, t tally) ([]model.Labelled, error) {
	e := &m.d.Edges[i]
	tuples, err := tuplesOf(ctx, s, e, src)
	if err != nil {
		return nil, err
	}
	chosen := [][]*value.Value{{}}
	if len(e.Chosen) > 0 {
		var err error
		if chosen, err = src.Choose(ctx, s, i); err != nil {
			return nil, fmt.Errorf("the choice of the edge %d: %w", i, err)
		}
		for _, c := range chosen {
			if len(c) != len(e.Chosen) {
				return nil, fmt.Errorf("the edge %d leaves %d names to choice, but the chooser gives %d values", i, len(e.Chosen), len(c))
			}
		}
	}
	count := t(i, len(tuples))
	defer count.done()
	calls := m.calls
	calls.count = count
	var out []model.Labelled
	for _, tuple := range tuples {
		if len(tuple) != len(e.Received) {
			return nil, fmt.Errorf("the edge %d receives %d fields, but the inputter gives %d values", i, len(e.Received), len(tuple))
		}
		fields := m.fields(i, s.Values, tuple)
		count.offer(e)
		afters, err := e.Step(calls, s.Values, fields, chosen)
		if err != nil {
			return nil, fmt.Errorf("the edge %d, %s --> %s: %w", i, e.Src, e.Dst, err)
		}
		count.took(e, len(distinct(afters)))
		if len(afters) == 0 {
			continue
		}
		if e.Guard == nil {
			return nil, fmt.Errorf("the edge %d, %s --> %s, gives no values of the leaves of its guard", i, e.Src, e.Dst)
		}
		guard, err := e.Guard(calls, s.Values, fields)
		if err != nil {
			return nil, fmt.Errorf("the leaves of the guard of the edge %d, %s --> %s: %w", i, e.Src, e.Dst, err)
		}
		ghosts, err := m.ghostsAfter(e, s, fields)
		if err != nil {
			return nil, fmt.Errorf("the edge %d, %s --> %s: %w", i, e.Src, e.Dst, err)
		}
		event := model.Event(e.Channel, e.Fields, fields)
		for _, a := range distinct(afters) {
			out = append(out, model.Labelled{Transition: model.Transition{Event: event, Next: model.State{Control: e.Dst, Values: a, Ghosts: ghosts}}, Edge: i, Values: fields, Guard: guard})
		}
	}
	return out, nil
}

// tuplesOf are the tuples of the values of the fields e receives at s, of
// src's inputter; the one empty tuple of an edge receiving none.
func tuplesOf(ctx context.Context, s model.State, e *Edge, src model.Sources) ([][]*value.Value, error) {
	if len(e.Received) == 0 {
		return [][]*value.Value{{}}, nil
	}
	tuples, err := src.Inputs(ctx, s, e.Channel)
	if err != nil {
		return nil, fmt.Errorf("the inputs of %s: %w", e.Channel, err)
	}
	return tuples, nil
}

// fields are the values of the fields of the edge i: each received of the
// tuple, in order, and each sent of the variable of its name in vars.
func (m *emittedModel) fields(i int, vars, tuple []*value.Value) []*value.Value {
	out := make([]*value.Value, len(m.sent[i]))
	next := 0
	for j, at := range m.sent[i] {
		if at >= 0 {
			out[j] = vars[at]
			continue
		}
		out[j] = tuple[next]
		next++
	}
	return out
}

// ghostsAfter are the ghosts after a step of e from s, of its fields: s's
// when no ghost is updated by its channel.
func (m *emittedModel) ghostsAfter(e *Edge, s model.State, fields []*value.Value) ([]*value.Value, error) {
	if !m.updated[e.Channel] {
		return s.Ghosts, nil
	}
	b := m.binding(e.Src, s)
	for j, f := range e.Fields {
		b[f.Name] = fields[j]
	}
	return m.calls.module.GhostsAfter(e.Channel, b)
}

// binding is what a ghost update or an invariant reads of s, whose
// control state is control: the ghosts and the variables, by name.
func (m *emittedModel) binding(control string, s model.State) glue.Binding {
	vars := m.d.Vars[control]
	b := make(glue.Binding, len(vars)+len(s.Ghosts))
	for i, g := range m.calls.module.Ghosts {
		b[g.Name] = s.Ghosts[i]
	}
	for i, v := range vars {
		b[v.Name] = s.Values[i]
		if m.calls.seen != nil {
			b[v.Name] = value.Visible(s.Values[i], nil)
		}
	}
	return b
}

func (m *emittedModel) Broken(_ context.Context, s model.State) ([]string, error) {
	if len(m.calls.module.Invariants) == 0 {
		return nil, nil
	}
	broken, err := m.calls.module.Broken(m.binding(s.Control, s))
	if err != nil {
		return nil, fmt.Errorf("emitted.Broken: the state %s: %w", s.Control, err)
	}
	return broken, nil
}

// Witness is the first step out of s of the values of the types widened
// beyond their samples, of the inputter and the chooser alike; "" when no
// type is or is built of a sample.
func (m *emittedModel) Witness(ctx context.Context, s model.State) (string, error) {
	if !m.calls.module.Sampled() {
		return "", nil
	}
	wide := model.Sources{
		Inputs: func(ctx context.Context, s model.State, channel string) ([][]*value.Value, error) {
			return m.inputs(ctx, s, channel, true)
		},
		Choose: func(ctx context.Context, _ model.State, edge int) ([][]*value.Value, error) {
			return model.Tuples(ctx, func(_ context.Context, typ string) ([]*value.Value, error) { return m.values(typ, true) }, m.d.Edges[edge].Chosen)
		},
	}
	for _, i := range m.out[s.Control] {
		ls, err := m.steps(ctx, s, i, wide, noTally)
		if err != nil {
			return "", fmt.Errorf("emitted.Witness: %w", err)
		}
		if len(ls) > 0 {
			return ls[0].Event, nil
		}
	}
	return "", nil
}

func (m *emittedModel) Edges() []model.Edge {
	out := make([]model.Edge, len(m.d.Edges))
	for i, e := range m.d.Edges {
		out[i] = e.Label
	}
	return out
}

func (m *emittedModel) Removed() map[string][]string { return m.d.Removed }

// Independent is the independence the diagram is annotated with.
func (m *emittedModel) Independent() core.Independence { return m.d.Independent }

// Counting is m counting the work it does at each edge as it is asked,
// and what it counted, summed (csdf/bmc/edgestats): each tuple of the
// fields of a step tried and offered to the guard, none pruned, the
// conjuncts of the guard evaluated, the guard held with the successors it
// gave, each valuation after the step checked, and what ranged over its
// type, a received field no input function gives (?f) and a name left to
// choice (x'). The walk does other work, so its counts may differ
// (docs/COMPILED_MODEL.md, step 1.5b).
func (m *emittedModel) Counting() (model.Model, model.Counted) {
	sum := newSumTally()
	c := *m
	c.tally = sum.step
	return &c, func() ([]report.EdgeStats, error) {
		return sum.stats(func(i int) string { return m.d.Edges[i].Described })
	}
}

// Leaves are those of each edge's Guard, of the variables of the state
// and the fields of the event: each received of the values given, each
// sent of the variable of its name.
func (m *emittedModel) Leaves() model.Leaves {
	return func(_ context.Context, s model.State, i int, received []*value.Value) ([][]*bool, error) {
		if i < 0 || i >= len(m.d.Edges) {
			return nil, fmt.Errorf("emitted.Leaves: no edge %d", i)
		}
		e := &m.d.Edges[i]
		if e.Src != s.Control {
			return nil, fmt.Errorf("emitted.Leaves: the edge %d is out of %s, not %s", i, e.Src, s.Control)
		}
		if len(received) != len(e.Received) {
			return nil, fmt.Errorf("emitted.Leaves: the edge %d receives %d fields, but %d values are given", i, len(e.Received), len(received))
		}
		if e.Guard == nil {
			return nil, fmt.Errorf("emitted.Leaves: the edge %d, %s --> %s, gives no values of the leaves of its guard", i, e.Src, e.Dst)
		}
		guard, err := e.Guard(m.calls, s.Values, m.fields(i, s.Values, received))
		if err != nil {
			return nil, fmt.Errorf("emitted.Leaves: the edge %d, %s --> %s: %w", i, e.Src, e.Dst, err)
		}
		return guard, nil
	}
}

// Symmetric is the representative of the renamings of a state by the
// symmetry the diagram is annotated with (symmetry.Renaming); none of a
// diagram not annotated, which a driver's --symmetry refuses
// (bmc.ErrNotRenaming).
func (m *emittedModel) Symmetric() (model.Representative, error) {
	sym := m.d.Symmetry
	if sym == nil {
		return nil, nil
	}
	vars := make(map[string][]string, len(m.d.Vars))
	for control, typed := range m.d.Vars {
		for _, v := range typed {
			vars[control] = append(vars[control], v.Name)
		}
	}
	return symmetry.New(symmetry.NewIDs(sym.Groups), sym.Names, sym.Fields, sym.Maps, vars).Representative(), nil
}

// distinct are afters, each once, in order.
func distinct(afters [][]*value.Value) [][]*value.Value {
	out := make([][]*value.Value, 0, len(afters))
	seen := map[uint64][]value.State{}
	for _, a := range afters {
		s := value.State(a)
		h := s.Hash()
		if slices.ContainsFunc(seen[h], s.Equal) {
			continue
		}
		seen[h] = append(seen[h], s)
		out = append(out, a)
	}
	return out
}
