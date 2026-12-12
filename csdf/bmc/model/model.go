// Package model is the state-transition model of a diagram as a driver
// reads it (docs/GLUE_PROTOCOL.md, Emitted models): the labelled
// transition system of the diagram given as three parts, its initial
// states, its transitioner and its inputter, and the further parts, each
// of which every model gives, empty when it has nothing of it. Go
// declares the type of the states, State, here, so a Go model has no part
// of the state space.
package model

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/guardtree"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lts"
)

// Tau is the event of an internal step and Tick that of termination.
const (
	Tau  = lts.Tau
	Tick = lts.Tick
)

// State is a state of a model: its control state, the values of its
// variables in declaration order and of its ghosts in the order of the
// checks data.
type State struct {
	Control string
	Values  []*value.Value
	Ghosts  []*value.Value
}

// Key is what s is told from another state by: its control state, its
// values and its ghosts, in order.
func (s State) Key() value.State {
	return slices.Concat(value.State{value.String(s.Control)}, s.Values, s.Ghosts)
}

// Terminated is the state after ✓, which has no pair.
var Terminated = State{Control: Tick}

// Transition is a pair of the transitioner: an event as taken, the
// channel with the values of its fields as csdfirbmc's trace writes it,
// and the state after it, Terminated after ✓.
type Transition struct {
	Event string
	Next  State
}

// Follow is the state t leads to, none after ✓: what a traversal follows
// (bfs.Traverse).
func (t Transition) Follow() (State, bool) { return t.Next, t.Event != Tick }

// Model is the parts of a model, in three groups (Core, Checked and
// Labels), each of which a model having nothing of answers empty. Each part
// answers a list, its order the order of exploration. Every part is safe
// for concurrent use: a driver asks them from several goroutines at
// once, of the states it expands at once, and each answers as it answers
// alone. Each part asked of a state takes the context of the driver's
// walk.
type Model interface {
	Core
	Checked
	Labels
	// Identity names what the model is made of, so that a dump is taken
	// up only by its model (docs/COMPILED_MODEL.md, The model).
	Identity() string
}

// Core is the parts of a model that say what the diagram does: the
// layout of a state, where it starts and the steps out of a state. A user
// of no checks and no labels, such as a lint of the state space, takes
// Core.
type Core interface {
	// Schema is the layout of a state: the names of its ghosts.
	Schema() Schema
	// Values are the values of the type typ of TYPES, the sample where
	// TYPES gives one; ErrUnbounded of a type it cannot enumerate.
	Values(ctx context.Context, typ string) ([]*value.Value, error)
	// Initial are the states the diagram starts in.
	Initial(ctx context.Context) ([]State, error)
	// Inputs are the tuples of values of the fields an event on channel
	// receives at s, in the order of the fields, each once.
	Inputs(ctx context.Context, s State, channel string) ([][]*value.Value, error)
	// LabelledTransitions are the pairs out of s, τ and ✓ among them,
	// each with the index of its edge, -1 for ✓. Every value of a step
	// not fixed by s comes from src: a received field's from its inputter,
	// a sent field no clause fixes and a variable the post leaves open
	// from its chooser. The guard and the post decide whether a step is
	// taken with the values given.
	LabelledTransitions(ctx context.Context, s State, src Sources) ([]Labelled, error)
}

// Checked is the parts of a model of its checks data: its invariants,
// and the bound of its sample.
type Checked interface {
	// Broken are the names of the invariants of the checks data broken at
	// s, in order; none when it gives none.
	Broken(ctx context.Context, s State) ([]string, error)
	// Witness is, for s with no pair, the first step a value of a received
	// field outside the inputter's sample enables, as taken; "" when none
	// enables anything, as with no sample.
	Witness(ctx context.Context, s State) (string, error)
}

// Labels is the parts of a model a driver reports by: material for a
// driver, not a part of the meaning, which observes events only.
type Labels interface {
	// Edges are the edges of the diagram's IR, by index.
	Edges() []Edge
	// Removed are the variables each pass over the model's diagram
	// removed from it, by the pass's name, which a report says: not in
	// the model, rather than absent; nil when no pass says so.
	Removed() map[string][]string
	// Independent are the maps whose instances move independently in
	// each control state, each with the edges that move one, by their
	// index, and the received field naming the instance, as the pass
	// csdfirbmcshrink -por annotates the model's diagram, which a driver's --por
	// reduces by; nil when no pass says so.
	Independent() core.Independence
	// Counting is the model counting what each edge takes as it is
	// asked, which a driver's --stats says, and what it counted once
	// nothing asks it any more; the model itself and nil when it counts
	// nothing.
	Counting() (Model, Counted)
	// Symmetric is the representative of the renamings of a state by the
	// IDs of the types the checks module declares SYMMETRIC, which a
	// driver's --symmetry stores a state by; nil when the model renames
	// nothing, an error when it refuses the declaration.
	Symmetric() (Representative, error)
	// Leaves are the values of the leaves of the guard of each edge out
	// of a state, taken or not, which the guard driver records; nil when
	// the model gives none, whose guard driver refuses it.
	Leaves() Leaves
}

// Leaves are the evaluations of the conjuncts of the guard of the edge of
// index edge out of s, of an event receiving received, a value per
// received field in order (Inputs): one per conjunct of the guard in
// order (Edge.Guard), of a status (guardtree.ConjunctStatus):
// NotEvaluated, as after a false one; Failed, as one reading what is
// missing fails the guard false, of no value of its leaves; Evaluated,
// of the value of each of its leaves in the order of
// guardtree.LeafPaths, nil of a leaf the guard does not evaluate, as ||
// and && short-circuit. Its readers refuse any other shape
// (guardtree.Decide). An edge not out of s is an error.
type Leaves func(ctx context.Context, s State, edge int, received []*value.Value) ([]guardtree.Conjunct, error)

// Representative is the one state a model stores each renaming of s by
// (Labels.Symmetric).
type Representative func(s State) (State, error)

// Counted is what a counting model counted each edge take
// (Labels.Counting), the most valuations checked first.
type Counted func() ([]report.EdgeStats, error)

// Inputter gives the tuples of values of the fields an event on channel
// receives at s.
type Inputter func(ctx context.Context, s State, channel string) ([][]*value.Value, error)

// Chooser gives the tuples of values of the names a step of the edge
// leaves to choice at s: the fields it sends that no clause fixes and the
// variables its post leaves open (Schema.Chosen[edge]), in that order.
type Chooser func(ctx context.Context, s State, edge int) ([][]*value.Value, error)

// Sources are where a step's values not fixed by its state come from.
type Sources struct {
	Inputs Inputter
	Choose Chooser
}

// ChooserOf is m's own chooser: at an edge, the product of m.Values of
// the types of the edge's chosen names (Schema.Chosen), in their order,
// one empty tuple of an edge choosing nothing.
func ChooserOf(m Core) Chooser {
	return func(ctx context.Context, _ State, edge int) ([][]*value.Value, error) {
		var names []Typed
		if chosen := m.Schema().Chosen; edge >= 0 && edge < len(chosen) {
			names = chosen[edge]
		}
		return Tuples(ctx, m.Values, names)
	}
}

// Tuples are the product of values of the types of names, in their order,
// the first outermost: one empty tuple of no name.
func Tuples(ctx context.Context, values func(ctx context.Context, typ string) ([]*value.Value, error), names []Typed) ([][]*value.Value, error) {
	out := [][]*value.Value{{}}
	for _, n := range names {
		vs, err := values(ctx, n.Type)
		if err != nil {
			return nil, fmt.Errorf("the values of %s, of the type %s: %w", n.Name, n.Type, err)
		}
		next := make([][]*value.Value, 0, len(out)*len(vs))
		for _, prefix := range out {
			for _, v := range vs {
				next = append(next, append(slices.Clip(prefix), v))
			}
		}
		out = next
	}
	return out, nil
}

// Own are m's own sources: its inputter and its chooser (ChooserOf), what
// a bounded model checker explores.
func Own(m Core) Sources { return Sources{Inputs: m.Inputs, Choose: ChooserOf(m)} }

// ErrUnbounded is what Inputs or Values answers of a set it cannot
// enumerate: an on_demand_record's records, or a proof model's set.
var ErrUnbounded = errors.New("unbounded")

// Transitions are the pairs of m.LabelledTransitions(s) of m's own
// sources (Own), without their edges: derived, so a model cannot give two
// answers that disagree.
func Transitions(ctx context.Context, m Core, s State) ([]Transition, error) {
	ls, err := m.LabelledTransitions(ctx, s, Own(m))
	if err != nil {
		return nil, err
	}
	out := make([]Transition, len(ls))
	for i, l := range ls {
		out[i] = l.Transition
	}
	return out, nil
}

// Schema is the layout of a state of a model: its control states, in the
// diagram's order; the variables of each control state, in declaration
// order, with their types; the type of each field of each channel, in
// order; the names of its ghosts, in the order of the checks data, which a
// report prints; and Chosen, by edge index, the names a step of the edge
// leaves to choice with their types, in the order a Chooser gives their
// values (nil for an edge choosing nothing).
type Schema struct {
	States   []string
	Vars     map[string][]Typed
	Channels map[string][]string
	Ghosts   []string
	Chosen   [][]Typed
}

// Typed is a name and the name of its type in TYPES.
type Typed struct {
	Name string
	Type string
}

// Labelled is a pair of the transitioner, the index of its edge and the
// values of the fields of its event, in the order of the edge's Fields;
// none for ✓.
type Labelled struct {
	Transition
	Edge   int
	Values []*value.Value
}

// Edge is what a driver reads of an edge of the IR: its source, the
// control state it leaves; the truth structures of the conjuncts of its
// guard, in order, whose leaves Leaves gives, nil when the model gives
// none; its channel and the
// fields of its event, in order, whether it is a self-loop, the names its
// guard and post read or write but the frames, the variables of its
// destination its step may change, and the ghosts its event updates, each
// sorted.
type Edge struct {
	Src           string
	Guard         []guardtree.Tree
	Channel       string
	Fields        []Field
	SelfLoop      bool
	ReadOrWritten []string
	Written       []string
	Ghosts        []string
}

// FieldIndex is the place of the field named name among e's fields, and
// whether e has one; -1 and false when it has not.
func (e Edge) FieldIndex(name string) (int, bool) {
	i := slices.IndexFunc(e.Fields, func(f Field) bool { return f.Name == name })
	return i, i >= 0
}

// Field is a field of the event of an edge: its name, and whether the
// process sends it rather than receives it.
type Field struct {
	Name string
	Send bool
}

// Receives is whether e's event receives a field.
func (e Edge) Receives() bool {
	return slices.ContainsFunc(e.Fields, func(f Field) bool { return !f.Send })
}

// Received are the values among fields, one per field of e's event in
// order, of the fields it receives, in order: what Leaves and Inputs take.
func (e Edge) Received(fields []*value.Value) []*value.Value {
	out := []*value.Value{}
	for i, f := range e.Fields {
		if !f.Send {
			out = append(out, fields[i])
		}
	}
	return out
}

// Event is the event of a step on channel as taken, as csdfirbmc writes
// it: the channel alone of no field, and otherwise each field with the
// value of values at its place, channel(f=v, ...).
func Event(channel string, fields []Field, values []*value.Value) string {
	if len(fields) == 0 {
		return channel
	}
	parts := make([]string, len(fields))
	for i, f := range fields {
		parts[i] = f.Name + "=" + value.PythonStr(values[i])
	}
	return channel + "(" + strings.Join(parts, ", ") + ")"
}
