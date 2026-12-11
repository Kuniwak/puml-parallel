package coretest

import (
	"slices"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lts"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
)

// OneState is a diagram of one state holding vars, each of the type Bit,
// as is every field of its edges.
func OneState(t testing.TB, state string, vars []string, init string, edges ...core.Edge) *core.Diagram {
	t.Helper()
	d := &core.Diagram{States: []string{state}, Vars: map[string][]string{state: vars}, Init: state, InitPost: MustParse(t, init), Edges: edges}
	for _, v := range vars {
		if d.Types == nil {
			d.Types = map[string]types.Type{}
		}
		d.Types[v] = types.Named("Bit")
	}
	for _, e := range edges {
		if len(e.Event.Fields) == 0 {
			continue
		}
		if d.Channels == nil {
			d.Channels = map[string][]types.Type{}
		}
		d.Channels[e.Event.Channel] = slices.Repeat([]types.Type{types.Named("Bit")}, len(e.Event.Fields))
	}
	return d
}

// Typed is d with the types of its variables vars and of its channels'
// fields channels in place of those it had.
func Typed(d *core.Diagram, vars map[string]types.Type, channels map[string][]types.Type) *core.Diagram {
	d.Types, d.Channels = vars, channels
	return d
}

// Loop is the edge from state to itself on e, under guard and post.
func Loop(t testing.TB, state string, e core.Event, guard, post string) core.Edge {
	t.Helper()
	return core.Edge{Src: state, Dst: state, Event: e, Guard: MustParse(t, guard), Post: MustParse(t, post)}
}

// Ev is the event on channel carrying fields.
func Ev(channel string, fields ...core.Field) core.Event {
	return core.Event{Channel: channel, Fields: fields}
}

// Bits is the environment of the type Bit, of 0 and 1, and of the atoms
// the diagrams of these builders compare bits with.
func Bits() core.Env {
	return core.Env{
		Types: map[string][]core.Value{"Bit": {0, 1}},
		Atoms: map[string]func([]core.Value) bool{
			"#0 = 0":      func(a []core.Value) bool { return a[0] == 0 },
			"#0 = #1":     func(a []core.Value) bool { return a[0] == a[1] },
			"#0 = 1 - #1": func(a []core.Value) bool { return a[0] == 1-a[1].(int) },
			"#0 = 1":      func(a []core.Value) bool { return a[0] == 1 },
		},
	}
}

// Transition is a transition of an LTS written by hand: from Src on Label
// to Dst.
type Transition struct {
	Src   lts.State
	Label string
	Dst   lts.State
}

// Tr is the transition from src on label to dst.
func Tr(src lts.State, label string, dst lts.State) Transition {
	return Transition{Src: src, Label: label, Dst: dst}
}

// HandLTS is the LTS of the transitions ts, starting at 0.
func HandLTS(ts ...Transition) *lts.LTS {
	l := lts.New(0)
	for _, t := range ts {
		l.Add(t.Src, t.Label, t.Dst)
	}
	return l
}
