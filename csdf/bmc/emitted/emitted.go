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

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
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
// channel; the fields of its event, in order; those it receives, in
// order, with their types, which the inputter gives; the variables of its
// target its post leaves open, in declaration order, with their types,
// which the chooser gives; its Step; its Guard, nil when
// it gives none; and Label, what a driver reads of it
// (model.Labels). A field it sends is the variable of its source of the
// field's name.
type Edge struct {
	Src, Dst, Channel string
	Fields            []model.Field
	Received          []model.Typed
	Chosen            []model.Typed
	Step              Step
	Guard             Guard
	Label             model.Edge
}

// Guard is the values of the leaves of the guard of an edge out of a state
// of the values vars, of an event of the values fields: per conjunct of
// the guard in order, the value of each of its leaves in the order of
// guardtree.LeafPaths.
type Guard func(c Calls, vars, fields []*value.Value) ([][]bool, error)

// Diagram is a diagram written as code: its control states, the
// variables of each and the type of each field of each channel
// (model.Schema); its start state, the variables of the start state its
// start post leaves open, and the start post, a Step; its edges, by
// index; the control states with an end edge; and the variables each pass
// over it removed (model.Labels).
type Diagram struct {
	States     []string
	Vars       map[string][]model.Typed
	Channels   map[string][]string
	Init       string
	InitChosen []model.Typed
	Initial    Step
	Edges      []Edge
	Ends       []string
	Removed    map[string][]string
}

// Calls are what the code of a step calls beyond the definitions: the
// functions of the environment the checks module declares.
type Calls struct {
	module checks.Module
	env    map[string]bool
}

// Decide is the truth of the function of the environment fn of args: as
// the checks module's ENVIRONMENT gives it, and, for a function it leaves
// to --env, as the environment given (model.Model.WithEnvironment) does.
func (c Calls) Decide(fn string, args ...*value.Value) (bool, error) {
	t, err := c.module.Decide(fn, args)
	if err != nil {
		return false, err
	}
	if t != nil {
		return *t, nil
	}
	b, ok := c.env[fn]
	if !ok {
		return false, &model.UndecidedError{Functions: []string{fn}}
	}
	return b, nil
}

// emittedModel is the model of a Diagram and its checks module.
type emittedModel struct {
	d         Diagram
	calls     Calls
	id        string
	out       map[string][]int // control state -> the indices of the edges out of it, in order
	sent      [][]int          // edge -> per field, the place of the variable of its source it sends, -1 for one received
	ends      map[string]bool
	updated   map[string]bool // channel -> whether a ghost is updated by it
	declared  []string
	left      []string
	undecided error // the functions left to --env, until WithEnvironment gives them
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
	m := &emittedModel{d: d, calls: Calls{module: module}, id: id, out: map[string][]int{}, ends: map[string]bool{}, updated: map[string]bool{}}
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
	m.declared, m.left = module.Needs()
	if len(m.left) > 0 {
		m.undecided = &model.UndecidedError{Functions: m.left}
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
	if m.undecided != nil {
		return nil, m.undecided
	}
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

// inputs are the product of the values of the types of the fields the
// first edge out of s on channel receives, wide with those beyond their
// samples; none of no such edge.
func (m *emittedModel) inputs(ctx context.Context, s model.State, channel string, wide bool) ([][]*value.Value, error) {
	for _, i := range m.out[s.Control] {
		if e := &m.d.Edges[i]; e.Channel == channel {
			return model.Tuples(ctx, func(_ context.Context, typ string) ([]*value.Value, error) { return m.values(typ, wide) }, e.Received)
		}
	}
	return nil, nil
}

func (m *emittedModel) LabelledTransitions(ctx context.Context, s model.State, src model.Sources) ([]model.Labelled, error) {
	if m.undecided != nil {
		return nil, m.undecided
	}
	if s.Control == model.Tick {
		return nil, nil
	}
	var out []model.Labelled
	for _, i := range m.out[s.Control] {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		ls, err := m.steps(ctx, s, i, src)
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

// Guards are the values of the guards of the edges out of s (Edge.Guard),
// of each tuple src's inputter gives; none of an edge of no Guard.
func (m *emittedModel) Guards(ctx context.Context, s model.State, src model.Sources) ([]model.Guarded, error) {
	if m.undecided != nil {
		return nil, m.undecided
	}
	var out []model.Guarded
	for _, i := range m.out[s.Control] {
		e := &m.d.Edges[i]
		if e.Guard == nil {
			continue
		}
		tuples, err := tuplesOf(ctx, s, e, src)
		if err != nil {
			return nil, fmt.Errorf("emitted.Guards: %w", err)
		}
		for _, tuple := range tuples {
			fields := m.fields(i, s.Values, tuple)
			g, err := e.Guard(m.calls, s.Values, fields)
			if err != nil {
				return nil, fmt.Errorf("emitted.Guards: the edge %d, %s --> %s: %w", i, e.Src, e.Dst, err)
			}
			out = append(out, model.Guarded{Edge: i, Values: fields, Guard: g})
		}
	}
	return out, nil
}

// steps are the pairs of the edge i out of s, of the values src gives.
func (m *emittedModel) steps(ctx context.Context, s model.State, i int, src model.Sources) ([]model.Labelled, error) {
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
	var out []model.Labelled
	for _, tuple := range tuples {
		if len(tuple) != len(e.Received) {
			return nil, fmt.Errorf("the edge %d receives %d fields, but the inputter gives %d values", i, len(e.Received), len(tuple))
		}
		fields := m.fields(i, s.Values, tuple)
		afters, err := e.Step(m.calls, s.Values, fields, chosen)
		if err != nil {
			return nil, fmt.Errorf("the edge %d, %s --> %s: %w", i, e.Src, e.Dst, err)
		}
		if len(afters) == 0 {
			continue
		}
		ghosts, err := m.ghostsAfter(e, s, fields)
		if err != nil {
			return nil, fmt.Errorf("the edge %d, %s --> %s: %w", i, e.Src, e.Dst, err)
		}
		event := model.Event(e.Channel, e.Fields, fields)
		for _, a := range distinct(afters) {
			out = append(out, model.Labelled{Transition: model.Transition{Event: event, Next: model.State{Control: e.Dst, Values: a, Ghosts: ghosts}}, Edge: i, Values: fields})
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
	}
	return b
}

func (m *emittedModel) Broken(_ context.Context, s model.State) ([]string, error) {
	if m.undecided != nil {
		return nil, m.undecided
	}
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
	if m.undecided != nil {
		return "", m.undecided
	}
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
		ls, err := m.steps(ctx, s, i, wide)
		if err != nil {
			return "", fmt.Errorf("emitted.Witness: %w", err)
		}
		if len(ls) > 0 {
			return ls[0].Event, nil
		}
	}
	return "", nil
}

func (m *emittedModel) WithEnvironment(env map[string]bool) (model.Model, error) {
	if len(m.left) == 0 {
		return model.WithoutEnvironment(m, env)
	}
	if err := model.CheckEnvironment(m.declared, m.left, env); err != nil {
		return nil, err
	}
	given := *m
	given.calls.env = env
	given.undecided = nil
	return &given, nil
}

func (m *emittedModel) Needs() model.Needs {
	return model.Needs{Declared: m.declared, LeftToEnv: m.left}
}

func (m *emittedModel) Edges() []model.Edge {
	out := make([]model.Edge, len(m.d.Edges))
	for i, e := range m.d.Edges {
		out[i] = e.Label
	}
	return out
}

func (m *emittedModel) Removed() map[string][]string { return m.d.Removed }

// Independent is none: the maps whose instances move independently are
// those of promotion, which no emitted model's diagram has, emit refusing
// a diagram annotated with an independence (compile.ShapeError).
func (m *emittedModel) Independent() core.Independence { return nil }

// Counting is m, counting nothing: an emitted model does not count what
// its edges take yet, so a driver's --stats refuses it (bmc.ErrNotCounting).
func (m *emittedModel) Counting() (model.Model, model.Counted) { return m, nil }

// Symmetric is none: an emitted model renames nothing of its states yet,
// so a driver's --symmetry refuses it (bmc.ErrNotRenaming).
func (m *emittedModel) Symmetric() (model.Representative, error) { return nil, nil }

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
