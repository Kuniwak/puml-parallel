// Package model is the state-transition model of a diagram as a driver
// reads it (docs/GLUE_COMMANDS.md, Emitted models): the labelled
// transition system of the diagram given as three parts, its initial
// states, its transitioner and its inputter, and the optional parts a
// model implements or not, each an interface of its own. Go declares the
// type of the states, State, here, so a Go model has no part of the state
// space.
package model

import (
	"errors"
	"slices"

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

// Model is the three parts every model gives, and the names of its
// ghosts, which a report prints. Each part answers a list, its order the
// order of exploration. Every part of a model, each optional part's
// included, is safe for concurrent use: a driver asks them from several
// goroutines at once, of the states it expands at once, and each answers
// as it answers alone. Environment is the exception: a driver asks it
// once, before any other part.
type Model interface {
	// Ghosts are the names of the ghosts of a state, in order.
	Ghosts() []string
	// Initial are the states the diagram starts in.
	Initial() ([]State, error)
	// Transitions are the pairs out of s, τ and ✓ among them; an edge
	// receiving fields gives a pair for each tuple of their values the
	// inputter gives.
	Transitions(s State) ([]Transition, error)
	// Inputs are the tuples of values of the fields an event on channel
	// receives at s, in the order of the fields, each once.
	Inputs(s State, channel string) ([][]*value.Value, error)
}

// EdgeLabels is the optional part naming the edge of the diagram's IR each
// pair comes from: material for a driver, not a part of the meaning,
// which observes events only.
type EdgeLabels interface {
	// Edges are the edges of the IR, by index.
	Edges() []Edge
	// LabelledTransitions are Transitions(s), each with the index of its
	// edge, -1 for ✓.
	LabelledTransitions(s State) ([]Labelled, error)
}

// Labelled is a pair of the transitioner, the index of its edge and the
// values of the fields of its event, in the order of the edge's Fields;
// none for ✓.
type Labelled struct {
	Transition
	Edge   int
	Values []*value.Value
}

// Edge is what a driver reads of an edge of the IR: its channel and the
// fields of its event, in order, whether it is a self-loop, the names its
// guard and post read or write but the frames, the variables of its
// destination its step may change, and the ghosts its event updates, each
// sorted.
type Edge struct {
	Channel       string
	Fields        []Field
	SelfLoop      bool
	ReadOrWritten []string
	Written       []string
	Ghosts        []string
}

// Field is a field of the event of an edge: its name, and whether the
// process sends it rather than receives it.
type Field struct {
	Name string
	Send bool
}

// Invariants is the optional part of the invariants of the checks data.
type Invariants interface {
	// Broken are the names of the invariants broken at s, in order.
	Broken(s State) ([]string, error)
}

// BeyondSample is the optional part telling a sample's bound from a
// deadlock.
type BeyondSample interface {
	// Witness is, for s with no pair, the first step a value of a received
	// field outside the inputter's sample enables, as taken, or "the end
	// edge" when such a value enables ✓; "" when none enables anything.
	Witness(s State) (string, error)
}

// Environment is the optional part of the functions of the environment
// the checks data leaves to --env.
type Environment interface {
	// WithEnvironment is the model, with the parts the checks data needs,
	// in which each function of env has its value; a driver asks it once,
	// before any other part, the model with this part answering no other.
	WithEnvironment(env map[string]bool) (Model, error)
}

// Removed is the optional part saying what passes over the model's
// diagram removed from it, which a report says: not in the model, rather
// than absent.
type Removed interface {
	// Removed are the variables each pass removed, by the pass's name;
	// nil when no pass says so.
	Removed() map[string][]string
}

// Needs are the parts the checks data needs of a model beyond the three:
// Invariants when it gives invariants, BeyondSample when a type is or is
// built of a sample, and Environment when it leaves a function of the
// environment to --env; Declared are the functions of the environment it
// declares, and LeftToEnv those of them it leaves to --env, each sorted.
type Needs struct {
	Invariants   bool
	BeyondSample bool
	Declared     []string
	LeftToEnv    []string
}

// Check refuses m lacking a part n says the checks data needs, naming the
// checks data and the part.
func (n Needs) Check(m Model) error {
	if _, ok := m.(Invariants); n.Invariants && !ok {
		return errors.New("the checks data gives invariants, and the model has no part of the invariants")
	}
	if _, ok := m.(BeyondSample); n.BeyondSample && !ok {
		return errors.New("the checks data gives a sample, and the model has no part beyond the sample")
	}
	return nil
}

// Prepare is the model a driver explores of m, env giving the functions
// of the environment: m, or, when the checks data leaves a function of
// the environment to env, the model m's part of the environment gives
// for env. It refuses env as CheckEnvironment does, m lacking the part of
// the environment the checks data needs, and the model lacking another
// part n says the checks data needs, naming the checks data and the part.
func (n Needs) Prepare(m Model, env map[string]bool) (Model, error) {
	if err := CheckEnvironment(n.Declared, n.LeftToEnv, env); err != nil {
		return nil, err
	}
	if len(n.LeftToEnv) > 0 {
		e, ok := m.(Environment)
		if !ok {
			return nil, errors.New("the checks data leaves a function of the environment to --env, and the model has no part of the environment")
		}
		var err error
		if m, err = e.WithEnvironment(env); err != nil {
			return nil, err
		}
	}
	if err := n.Check(m); err != nil {
		return nil, err
	}
	return m, nil
}
