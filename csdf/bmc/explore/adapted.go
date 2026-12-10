package explore

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

// Adapted is the walk of a diagram presented as a model.Model
// (docs/GLUE_COMMANDS.md, Emitted models): each part asks
// the steps the walk takes of a state, and adds no state of its own.
type Adapted struct {
	m        *Model
	symmetry Symmetric
	checks   glue.Checks
	sides    func() Side
	walks    sync.Pool // of *walk, each over a side of its own
	newWalk  func() (*walk, error)
	edges    []model.Edge
	id       string
}

var _ model.Model = (*Adapted)(nil)

// Symmetric gives what symmetry reduction asks of the glue's language,
// read when a driver first asks it (Adapted.Symmetric); nil answers of a
// glue that answers none (NoSymmetry).
type Symmetric func() (*Symmetry, error)

// NoSymmetry is the Symmetric of a glue answering nothing of symmetry:
// its model renames nothing.
func NoSymmetry() (*Symmetry, error) { return nil, nil }

// Adapt is the model of m, each side sides gives answering the atoms and
// the checks module, which gave checks, and env the functions of the
// environment as Options.Env does; symmetry answers what symmetry
// reduction asks of the glue's language. Each goroutine asking the model at once
// asks a side sides gives it, of its own; sides wraps a side in a cache
// (Cached) when it should. A diagram the walk refuses is refused, and so
// are env and checks that Options.Env and checks refuse. Its identity is
// id.
func Adapt(m *Model, checks glue.Checks, sides func() Side, env map[string]bool, id string, symmetry Symmetric) (*Adapted, error) {
	newWalk := func() (*walk, error) { return newUnbounded(m, checks, sides(), Options{Env: env}) }
	first, err := newWalk()
	if err != nil {
		return nil, fmt.Errorf("explore.Adapt: %w", err)
	}
	a := &Adapted{m: m, checks: checks, sides: sides, edges: Edges(m, checks), newWalk: newWalk, id: id, symmetry: symmetry}
	a.walks.Put(first)
	return a, nil
}

// Symmetric is the representative of the renamings of a state
// (symmetry reduction, csdfbmc.symmetry), as the walk with
// Options.Symmetry stores a state by; nil when the glue answers nothing
// of symmetry, and the walk's refusal of the declaration of SYMMETRIC.
func (a *Adapted) Symmetric() (model.Representative, error) {
	answers, err := a.symmetry()
	if err != nil {
		return nil, fmt.Errorf("explore.Adapted.Symmetric: %w", err)
	}
	if answers == nil {
		return nil, nil
	}
	sy, err := with(a, func(w *walk) (*symmetry, error) {
		return newSymmetry(a.m, a.checks, w.side, *answers, w.types, w.env)
	})
	if err != nil {
		return nil, err
	}
	return func(s model.State) (model.State, error) {
		if s.Control == model.Tick {
			return s, nil
		}
		least, err := sy.canonical(s.Control, s.Values, s.Ghosts)
		if err != nil {
			return model.State{}, err
		}
		return model.State{Control: s.Control, Values: least, Ghosts: s.Ghosts}, nil
	}, nil
}

// Counting is a's model counting what each edge takes as it is asked
// (Options.Stats), each walk of it with a counter of its own, and what
// they counted, summed, which it says once nothing asks the model any
// more (report.Result.Stats).
func (a *Adapted) Counting() (model.Model, model.Counted) {
	var mu sync.Mutex
	var counters []*counter
	counted := &Adapted{m: a.m, checks: a.checks, sides: a.sides, edges: a.edges, id: a.id, newWalk: func() (*walk, error) {
		w, err := a.newWalk()
		if err != nil {
			return nil, err
		}
		c := newCounter()
		w.ev.obs = c
		mu.Lock()
		defer mu.Unlock()
		counters = append(counters, c)
		return w, nil
	}}
	return counted, func() ([]report.EdgeStats, error) {
		mu.Lock()
		defer mu.Unlock()
		sum := newCounter()
		for _, c := range counters {
			sum.add(c)
		}
		return sum.stats(a.m)
	}
}

// Open is the model of a diagram whose checks leave functions of the
// environment to Options.Env: WithEnvironment gives the model to explore,
// Schema, Edges and Removed answer as that model does, and every other
// part refuses, naming the functions nothing decides.
type Open struct {
	m        *Model
	symmetry Symmetric
	checks   glue.Checks
	sides    func() Side
	left     *UndecidedError
	id       string
}

var _ model.Model = (*Open)(nil)

// AdaptOpen is the model of m, sides and checks as Adapt makes it, but with
// the functions of the environment checks leaves to Options.Env given by
// WithEnvironment; checks leaving none is Adapt's model with env nil.
func AdaptOpen(m *Model, checks glue.Checks, sides func() Side, id string, symmetry Symmetric) (model.Model, error) {
	_, left := environmentOf(checks.Environment)
	if len(left) == 0 {
		return Adapt(m, checks, sides, nil, id, symmetry)
	}
	return &Open{m: m, checks: checks, sides: sides, left: &UndecidedError{Functions: left}, id: id, symmetry: symmetry}, nil
}

func (o *Open) Identity() string    { return o.id }
func (a *Adapted) Identity() string { return a.id }

func (o *Open) WithEnvironment(env map[string]bool) (model.Model, error) {
	return Adapt(o.m, o.checks, o.sides, env, o.id, o.symmetry)
}

func (o *Open) Schema() model.Schema                           { return schemaOf(o.checks) }
func (o *Open) Initial(context.Context) ([]model.State, error) { return nil, o.left }
func (o *Open) Inputs(context.Context, model.State, string) ([][]*value.Value, error) {
	return nil, o.left
}
func (o *Open) Edges() []model.Edge { return Edges(o.m, o.checks) }
func (o *Open) LabelledTransitions(context.Context, model.State, model.Sources) ([]model.Labelled, error) {
	return nil, o.left
}
func (o *Open) Guards(context.Context, model.State, model.Sources) ([]model.Guarded, error) {
	return nil, o.left
}
func (o *Open) Broken(context.Context, model.State) ([]string, error) { return nil, o.left }
func (o *Open) Witness(context.Context, model.State) (string, error)  { return "", o.left }
func (o *Open) Removed() map[string][]string                          { return o.m.removed }
func (o *Open) Independent() core.Independence                        { return o.m.independent }

// Symmetric refuses, naming the functions nothing decides: the model
// renaming is the one WithEnvironment gives.
func (o *Open) Symmetric() (model.Representative, error) { return nil, o.left }

// Counting counts nothing: the model counting is the one WithEnvironment
// gives.
func (o *Open) Counting() (model.Model, model.Counted) { return o, nil }

// WithEnvironment is the model of the same diagram in which each function
// of the environment env gives has its value, as Options.Env gives it.
func (a *Adapted) WithEnvironment(env map[string]bool) (model.Model, error) {
	return Adapt(a.m, a.checks, a.sides, env, a.id, a.symmetry)
}

func (o *Open) Needs() model.Needs    { return needsOf(o.checks) }
func (a *Adapted) Needs() model.Needs { return needsOf(a.checks) }

// needsOf are what checks needs of the environment.
func needsOf(checks glue.Checks) model.Needs {
	declared, left := environmentOf(checks.Environment)
	return model.Needs{Declared: declared, LeftToEnv: left}
}

// with runs f on a walk no other goroutine uses.
func with[T any](a *Adapted, f func(w *walk) (T, error)) (T, error) {
	w, ok := a.walks.Get().(*walk)
	if !ok {
		var err error
		if w, err = a.newWalk(); err != nil {
			var zero T
			return zero, err
		}
	}
	defer a.walks.Put(w)
	return f(w)
}

func (a *Adapted) Schema() model.Schema { return schemaOf(a.checks) }

func (a *Adapted) Values(_ context.Context, typ string) ([]*value.Value, error) {
	return valuesOf(a.checks, typ)
}

func (o *Open) Values(_ context.Context, typ string) ([]*value.Value, error) {
	return valuesOf(o.checks, typ)
}

// valuesOf are the values of the type typ of checks, its sample where it
// gives one; model.ErrUnbounded of an on_demand_record.
func valuesOf(checks glue.Checks, typ string) ([]*value.Value, error) {
	vs, err := typeSet{types: checks.Types}.carrier(typ)
	var unlistable *UnlistableError
	if errors.As(err, &unlistable) {
		return nil, fmt.Errorf("explore.Adapted.Values: %w: %w", model.ErrUnbounded, err)
	}
	if err != nil {
		return nil, fmt.Errorf("explore.Adapted.Values: %w", err)
	}
	return slices.Clone(vs), nil
}

// schemaOf is the layout of a state of checks: the names of its ghosts,
// in order.
func schemaOf(checks glue.Checks) model.Schema {
	ghosts := make([]string, len(checks.Ghosts))
	for i, g := range checks.Ghosts {
		ghosts[i] = g.Name
	}
	return model.Schema{Ghosts: ghosts}
}

func (a *Adapted) Initial(context.Context) ([]model.State, error) {
	return with(a, func(w *walk) ([]model.State, error) {
		starts, err := w.successorValues(a.m.initPost, map[string]*value.Value{}, a.m.init, "the start edge")
		if err != nil {
			return nil, fmt.Errorf("explore.Adapted.Initial: %w", err)
		}
		ghosts := make([]*value.Value, len(a.checks.Ghosts))
		for i, g := range a.checks.Ghosts {
			ghosts[i] = g.Initial
		}
		out := make([]model.State, len(starts))
		for i, vars := range starts {
			out[i] = model.State{Control: a.m.init, Values: vars, Ghosts: slices.Clone(ghosts)}
		}
		return out, nil
	})
}

// Guards are none: the walk evaluates a guard as a whole, not its leaves,
// and the adapter goes with it (#515, step 1.6).
func (a *Adapted) Guards(context.Context, model.State, model.Sources) ([]model.Guarded, error) {
	return nil, nil
}

// LabelledTransitions are the pairs out of s the walk takes: the adapter
// draws the values of a step as the walk does, reading no source of src,
// and says nothing left to choice (Schema.Chosen); a model whose
// transitions are code reads them (docs/COMPILED_MODEL.md).
func (a *Adapted) LabelledTransitions(_ context.Context, s model.State, _ model.Sources) ([]model.Labelled, error) {
	if s.Control == model.Tick {
		return nil, nil
	}
	return with(a, func(w *walk) ([]model.Labelled, error) {
		vs := w.stateOf(s.Control, s.Values, s.Ghosts)
		ts, err := w.transitions(vs)
		if err != nil {
			return nil, fmt.Errorf("explore.Adapted.Transitions: %w", err)
		}
		out := make([]model.Labelled, 0, len(ts)+1)
		for _, t := range ts {
			sid, vars, ghosts := w.parts(t.state)
			out = append(out, model.Labelled{Transition: model.Transition{Event: t.label, Next: model.State{Control: sid, Values: vars, Ghosts: ghosts}}, Edge: t.edge, Values: a.valuesOf(t)})
		}
		if w.canEnd(vs) {
			out = append(out, model.Labelled{Transition: model.Transition{Event: model.Tick, Next: model.Terminated}, Edge: -1})
		}
		return out, nil
	})
}

// valuesOf are the values of the fields of t's event, in its edge's order.
func (a *Adapted) valuesOf(t transition) []*value.Value {
	fields := a.m.edges[t.edge].fields
	out := make([]*value.Value, len(fields))
	for i, f := range fields {
		out[i] = t.before[f.Name]
	}
	return out
}

func (a *Adapted) Inputs(_ context.Context, s model.State, channel string) ([][]*value.Value, error) {
	return with(a, func(w *walk) ([][]*value.Value, error) {
		var out [][]*value.Value
		seen := value.NewVisited(value.NewInterner())
		for _, i := range a.m.out[s.Control] {
			e := &a.m.edges[i]
			if e.channel != channel {
				continue
			}
			received := e.received()
			err := w.steps(s.Control, s.Values, e, func(before map[string]*value.Value, _ [][]*value.Value) (bool, error) {
				tuple := make(value.State, len(received))
				for j, f := range received {
					tuple[j] = before[f]
				}
				if _, added := seen.Add(tuple); added {
					out = append(out, tuple)
				}
				return true, nil
			})
			if err != nil {
				return nil, fmt.Errorf("explore.Adapted.Inputs: %w", err)
			}
		}
		return out, nil
	})
}

func (a *Adapted) Edges() []model.Edge { return a.edges }

func (a *Adapted) Removed() map[string][]string { return a.m.removed }

// Independent is the independence the model's diagram is annotated with.
func (a *Adapted) Independent() core.Independence { return a.m.independent }

// Edges are the edges of m as a driver reads them (model.Labels), checks
// giving the ghosts each event updates.
func Edges(m *Model, checks glue.Checks) []model.Edge {
	out := make([]model.Edge, len(m.edges))
	for i := range m.edges {
		e := &m.edges[i]
		var ghosts []string
		for _, g := range checks.Ghosts {
			if _, ok := g.Updates[e.channel]; ok {
				ghosts = append(ghosts, g.Name)
			}
		}
		slices.Sort(ghosts)
		fields := make([]model.Field, len(e.fields))
		for j, f := range e.fields {
			fields[j] = model.Field{Name: f.Name, Send: f.Send}
		}
		out[i] = model.Edge{Channel: e.channel, Fields: fields, SelfLoop: e.src == e.dst, ReadOrWritten: slices.Sorted(maps.Keys(readOrWritten(e))),
			Written: slices.Sorted(maps.Keys(written(e, m.vars[e.dst]))), Ghosts: ghosts}
	}
	return out
}

func (a *Adapted) Broken(_ context.Context, s model.State) ([]string, error) {
	if len(a.checks.Invariants) == 0 {
		return nil, nil
	}
	return with(a, func(w *walk) ([]string, error) {
		broken, err := w.side.Invariants([]glue.Binding{w.binding(w.before(s.Control, s.Values, nil), s.Ghosts)})
		if err != nil {
			return nil, fmt.Errorf("explore.Adapted.Broken: the state %s: %w", s.Control, err)
		}
		return broken[0], nil
	})
}

func (a *Adapted) Witness(_ context.Context, s model.State) (string, error) {
	return with(a, func(w *walk) (string, error) {
		witness, err := w.boundWitness(w.stateOf(s.Control, s.Values, s.Ghosts))
		if err != nil {
			return "", fmt.Errorf("explore.Adapted.Witness: %w", err)
		}
		return witness, nil
	})
}
