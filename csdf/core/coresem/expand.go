// Package coresem is the meaning of a csdf/core diagram: its expansion to
// an LTS, which the tests of core's constructors check them against.
package coresem

import (
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lts"
)

// Expand is the meaning of d (docs/CLAUSE_DESIGN.md): the graph without
// state variables, over the values env gives. A label is the channel and
// the values of the event's fields, joined by "."; an internal event is τ,
// and an end edge is ✓, to a state where nothing happens (SKIP).
func Expand(d *core.Diagram, env core.Env) (*lts.LTS, error) {
	x := &expander{d: d, env: env, ids: map[string]lts.State{}, terminated: -1}
	inits, err := x.posts(d.Init, map[string]core.Value{}, d.InitPost)
	if err != nil {
		return nil, fmt.Errorf("coresem.Expand: the start edge: %w", err)
	}
	// A start edge with several initial values is an internal choice
	// among them.
	root := x.fresh()
	out := lts.New(root)
	for _, v := range inits {
		id, _ := x.id(d.Init, v)
		out.Add(root, lts.Tau, id)
	}
	for len(x.queue) > 0 {
		cur := x.queue[0]
		x.queue = x.queue[1:]
		if err := x.step(out, cur); err != nil {
			return nil, fmt.Errorf("coresem.Expand: %w", err)
		}
	}
	return out, nil
}

type node struct {
	state string
	vars  map[string]core.Value
}

type expander struct {
	d     *core.Diagram
	env   core.Env
	ids   map[string]lts.State
	nodes []node
	queue []lts.State
	next  int
	// terminated is the state after ✓, from which nothing happens, made
	// once an end edge is taken; -1 before.
	terminated lts.State
}

func (x *expander) fresh() lts.State {
	id := x.next
	x.next++
	x.nodes = append(x.nodes, node{})
	return id
}

func (x *expander) id(state string, vars map[string]core.Value) (lts.State, bool) {
	k := state + "|" + core.Key(core.Map(vars))
	if id, ok := x.ids[k]; ok {
		return id, false
	}
	id := x.fresh()
	x.nodes[id] = node{state: state, vars: vars}
	x.ids[k] = id
	x.queue = append(x.queue, id)
	return id, true
}

func (x *expander) step(out *lts.LTS, cur lts.State) error {
	n := x.nodes[cur]
	for _, e := range x.d.Ends {
		if e.Src != n.state {
			continue
		}
		if x.terminated < 0 {
			x.terminated = x.fresh()
		}
		out.Add(cur, lts.Tick, x.terminated)
	}
	for _, e := range x.d.Edges {
		if e.Src != n.state {
			continue
		}
		offers, err := x.offers(e.Event)
		if err != nil {
			return fmt.Errorf("%s --> %s : %s: %w", e.Src, e.Dst, e.Event.Channel, err)
		}
		for _, fields := range offers {
			before := map[string]core.Value{}
			for k, v := range n.vars {
				before[k] = v
			}
			for k, v := range fields {
				before[k] = v
			}
			label, err := x.label(e.Event, before)
			if err != nil {
				return err
			}
			ok, err := core.Holds(e.Guard, x.env, x.d.Families, before, nil)
			if err != nil {
				return fmt.Errorf("%s --> %s : %s: the guard: %w", e.Src, e.Dst, e.Event.Channel, err)
			}
			if !ok {
				continue
			}
			nexts, err := x.posts(e.Dst, before, e.Post)
			if err != nil {
				return fmt.Errorf("%s --> %s : %s: the post: %w", e.Src, e.Dst, e.Event.Channel, err)
			}
			for _, v := range nexts {
				id, _ := x.id(e.Dst, v)
				out.Add(cur, label, id)
			}
		}
	}
	return nil
}

// offers are the values of the fields an event receives, every combination
// of the types its channel declares of them.
func (x *expander) offers(e core.Event) ([]map[string]core.Value, error) {
	out := []map[string]core.Value{{}}
	for i, f := range e.Fields {
		if f.Send {
			continue
		}
		t, err := x.d.FieldType(e, i)
		if err != nil {
			return nil, err
		}
		vals, err := x.env.Values(t.String())
		if err != nil {
			return nil, fmt.Errorf("the field %s: %w", f.Name, err)
		}
		var grown []map[string]core.Value
		for _, o := range out {
			for _, v := range vals {
				m := map[string]core.Value{}
				for k, w := range o {
					m[k] = w
				}
				m[f.Name] = v
				grown = append(grown, m)
			}
		}
		out = grown
	}
	return out, nil
}

func (x *expander) label(e core.Event, vals map[string]core.Value) (string, error) {
	if e.Channel == core.Tau {
		return lts.Tau, nil
	}
	parts := []string{e.Channel}
	for _, f := range e.Fields {
		v, ok := vals[f.Name]
		if !ok {
			return "", fmt.Errorf("%s sends %s, which is bound neither by the state nor by the event", e.Channel, f.Name)
		}
		parts = append(parts, labelOf(v))
	}
	return strings.Join(parts, "."), nil
}

// labelOf is v as an event's label writes it: a string as it is, as an
// ID reads, and any other value by its core.Key.
func labelOf(v core.Value) string {
	if s, ok := v.(string); ok {
		return s
	}
	return core.Key(v)
}

// posts are the values of dst's variables that post allows after a step
// from before.
func (x *expander) posts(dst string, before map[string]core.Value, post clause.And) ([]map[string]core.Value, error) {
	cands := []map[string]core.Value{{}}
	for _, v := range x.d.Vars[dst] {
		t, err := x.d.VarType(v)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", dst, err)
		}
		vals, err := x.env.Values(t.String())
		if err != nil {
			return nil, fmt.Errorf("the variable %s: %w", v, err)
		}
		var grown []map[string]core.Value
		for _, c := range cands {
			for _, val := range vals {
				m := map[string]core.Value{}
				for k, w := range c {
					m[k] = w
				}
				m[v] = val
				grown = append(grown, m)
			}
		}
		cands = grown
	}
	var out []map[string]core.Value
	for _, c := range cands {
		ok, err := core.Holds(post, x.env, x.d.Families, before, c)
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, c)
		}
	}
	return out, nil
}
