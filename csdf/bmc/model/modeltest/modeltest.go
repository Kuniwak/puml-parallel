// Package modeltest is models of control states alone for the tests of
// the drivers (csdf/bmc/godriver, csdf/bmc/witness): a graph, its pairs
// given by the edges they come from, each further part of a model
// (csdf/bmc/model) empty, and a further part given in place of the empty one.
package modeltest

import (
	"context"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// State is the state of the control state c, of no variable and no ghost.
func State(c string) model.State {
	return model.State{Control: c, Values: []*value.Value{}, Ghosts: []*value.Value{}}
}

// Pair is a pair out of a control state: the index of its edge, -1 for
// ✓, the values of its fields and the control state after it.
type Pair struct {
	Edge   int
	Values []*value.Value
	Next   string
}

// End is the pair of ✓.
var End = Pair{Edge: -1}

// Graph is a model of control states alone, of no ghost: its start
// states, its edges by index and the pairs out of each control state.
// Its types are Types, the names each edge leaves to choice Chosen,
// which it reads no source of. It has no invariant, no sample, no function of the environment and
// nothing removed; it needs of the environment what Needed says.
type Graph struct {
	Starts []string
	Labels []model.Edge
	Pairs  map[string][]Pair
	Needed model.Needs
	Types  map[string][]*value.Value
	Chosen [][]model.Typed
}

func (g *Graph) Schema() model.Schema { return model.Schema{Chosen: g.Chosen} }

// Values are the values of typ of Types, an error of a type it has not.
func (g *Graph) Values(_ context.Context, typ string) ([]*value.Value, error) {
	vs, ok := g.Types[typ]
	if !ok {
		return nil, fmt.Errorf("modeltest.Graph: no type %q", typ)
	}
	return vs, nil
}

func (g *Graph) Initial(context.Context) ([]model.State, error) {
	var out []model.State
	for _, c := range g.Starts {
		out = append(out, State(c))
	}
	return out, nil
}

func (g *Graph) Inputs(context.Context, model.State, string) ([][]*value.Value, error) {
	return nil, nil
}

func (g *Graph) Edges() []model.Edge { return g.Labels }

// Guards are none: a graph has no guards.
func (g *Graph) Guards(context.Context, model.State, model.Sources) ([]model.Guarded, error) {
	return nil, nil
}

func (g *Graph) LabelledTransitions(_ context.Context, s model.State, _ model.Sources) ([]model.Labelled, error) {
	var out []model.Labelled
	for _, p := range g.Pairs[s.Control] {
		if p.Edge < 0 {
			out = append(out, model.Labelled{Transition: model.Transition{Event: model.Tick, Next: model.Terminated}, Edge: -1})
			continue
		}
		out = append(out, model.Labelled{Transition: model.Transition{Event: g.Labels[p.Edge].Channel, Next: State(p.Next)}, Edge: p.Edge, Values: p.Values})
	}
	return out, nil
}

func (g *Graph) Broken(context.Context, model.State) ([]string, error) { return nil, nil }

func (g *Graph) Witness(context.Context, model.State) (string, error) { return "", nil }

func (g *Graph) WithEnvironment(env map[string]bool) (model.Model, error) {
	return model.WithoutEnvironment(g, env)
}

func (g *Graph) Removed() map[string][]string { return nil }

// Independent is nil: no pass annotates a graph.
func (g *Graph) Independent() core.Independence { return nil }

// Symmetric renames nothing.
func (g *Graph) Symmetric() (model.Representative, error) { return nil, nil }

// Counting counts nothing.
func (g *Graph) Counting() (model.Model, model.Counted) { return g, nil }

// Identity is the graph's, none.
func (g *Graph) Identity() string { return "" }

func (g *Graph) Needs() model.Needs { return g.Needed }

// Needing is g needing n of the environment.
func (g *Graph) Needing(n model.Needs) *Graph {
	g.Needed = n
	return g
}

// Chain is s0 -e0-> s1 -e1-> … of n states, the last stuck.
func Chain(n int) *Graph {
	g := &Graph{Starts: []string{"s0"}, Pairs: map[string][]Pair{}}
	for i := 0; i+1 < n; i++ {
		g.Labels = append(g.Labels, model.Edge{Channel: fmt.Sprintf("e%d", i)})
		g.Pairs[fmt.Sprintf("s%d", i)] = []Pair{{Edge: i, Next: fmt.Sprintf("s%d", i+1)}}
	}
	return g
}

// Tree is the tree of the given branching and depth from r, the i-th
// child of c named c.i and reached by the edge ei, each leaf stuck.
func Tree(branching, depth int) *Graph {
	g := &Graph{Starts: []string{"r"}, Pairs: map[string][]Pair{}}
	for i := range branching {
		g.Labels = append(g.Labels, model.Edge{Channel: fmt.Sprintf("e%d", i)})
	}
	level := []string{"r"}
	for range depth {
		var next []string
		for _, c := range level {
			for i := range branching {
				child := fmt.Sprintf("%s.%d", c, i)
				g.Pairs[c] = append(g.Pairs[c], Pair{Edge: i, Next: child})
				next = append(next, child)
			}
		}
		level = next
	}
	return g
}

// Checked is a graph with invariants: Broken says which
// are broken at a control state.
type Checked struct {
	*Graph
	ByControl map[string][]string
}

func (c *Checked) WithEnvironment(env map[string]bool) (model.Model, error) {
	return model.WithoutEnvironment(c, env)
}

func (c *Checked) Broken(_ context.Context, s model.State) ([]string, error) {
	return c.ByControl[s.Control], nil
}

// Sampled is a graph with a sample: Witness says the
// step a value beyond it enables at a control state.
type Sampled struct {
	*Graph
	ByControl map[string]string
}

func (s *Sampled) WithEnvironment(env map[string]bool) (model.Model, error) {
	return model.WithoutEnvironment(s, env)
}

func (s *Sampled) Witness(_ context.Context, st model.State) (string, error) {
	return s.ByControl[st.Control], nil
}

// Gated is a graph with a function of the environment: the model in which
// the function "open" has a value is Open's graph by that value.
type Gated struct {
	*Graph
	Open map[bool]*Graph
}

func (g *Gated) WithEnvironment(env map[string]bool) (model.Model, error) {
	return g.Open[env["open"]], nil
}

// Reduced is a graph whose diagram a pass removed variables from.
type Reduced struct {
	*Graph
	ByPass map[string][]string
}

func (r *Reduced) WithEnvironment(env map[string]bool) (model.Model, error) {
	return model.WithoutEnvironment(r, env)
}

func (r *Reduced) Removed() map[string][]string { return r.ByPass }

// EndingAt is g with ✓ the only pair out of the control state c.
func (g *Graph) EndingAt(c string) *Graph {
	g.Pairs[c] = []Pair{End}
	return g
}
