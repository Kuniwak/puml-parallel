// Package coretest builds, from Go values, what tests of csdf/core
// diagrams read: the diagram JSON as csdfpromote -format json prints it,
// diagrams, clauses, environments and LTSs written by hand, and the checks
// they share.
package coretest

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
)

// Edge is an edge of a diagram of one channel, start: from Src to Dst,
// its fields Fields, under Guard, at Line.
type Edge struct {
	Src, Dst string
	Fields   []core.Field
	Guard    []clause.Formula
	Line     int
}

// Recv is the field name received, Send the field name sent.
func Recv(name string) core.Field { return core.Field{Name: name} }
func Send(name string) core.Field { return core.Field{Send: true, Name: name} }

// Inputs is @inputs(fn | ins | outs), each a variable before the step.
func Inputs(fn string, ins []string, outs ...string) clause.Builtin {
	var args []clause.Term
	for _, n := range append(append([]string{}, ins...), outs...) {
		args = append(args, clause.Free{Name: n})
	}
	return clause.Builtin{Op: clause.OpInputs, Function: fn, Inputs: len(ins), Args: args}
}

// TwoArities is the diagram whose edges from a, holding n, at line 7, and
// from b, holding n and m, at line 8, both receive job given by Jobs: of n
// on the first, and of second on the second.
func TwoArities(t testing.TB, second ...string) []byte {
	t.Helper()
	job := []core.Field{Recv("job")}
	return JSON(t, map[string][]string{"a": {"n"}, "b": {"n", "m"}}, []string{"a", "b"}, []string{"Job"},
		Edge{Src: "a", Dst: "b", Fields: job, Guard: []clause.Formula{Inputs("Jobs", []string{"n"}, "job")}, Line: 7},
		Edge{Src: "b", Dst: "a", Fields: job, Guard: []clause.Formula{Inputs("Jobs", second, "job")}, Line: 8})
}

// JSON is the diagram whose states hold vars, each variable of the type
// N, the first state the start, and whose edges are edges, the channel
// start carrying fields of the types fieldTypes.
func JSON(t testing.TB, vars map[string][]string, states []string, fieldTypes []string, edges ...Edge) []byte {
	t.Helper()
	d := &core.Diagram{PostMode: core.PostModePredicate, Name: "D", States: states, Vars: vars, Types: map[string]types.Type{}, Channels: map[string][]types.Type{}, Init: states[0], InitDrawn: []core.Position{{File: "d.puml", Line: 3}}}
	for _, vs := range vars {
		for _, v := range vs {
			d.Types[v] = types.Named("N")
		}
	}
	for _, ft := range fieldTypes {
		d.Channels["start"] = append(d.Channels["start"], types.Named(ft))
	}
	for _, e := range edges {
		d.Edges = append(d.Edges, core.Edge{Src: e.Src, Dst: e.Dst, Event: core.Event{Channel: "start", Fields: e.Fields}, Guard: clause.And{Conjuncts: e.Guard}, Drawn: []core.Position{{File: "d.puml", Line: e.Line}}})
	}
	data, err := core.MarshalDiagram(d)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
