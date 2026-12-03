package explore_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/Kuniwak/puml-parallel/v12/csdf/bmc/explore"
)

// busyChecks is the checks module of the diagrams busyDiagram writes.
const busyChecks = "csdf/bmc/explore/testdata/busy/busy_checks.py"

// busyDiagram is the diagram JSON, as csdfpromote writes it, of the map
// cs of the instances of K, each made at the local state s0 and stepping
// from s<i> to s<i+1>, around locals local states, drawing its fields a
// and b from the input function Pairs and keeping c and d. Most of the
// values a walk of it tries pass the guard, and each post frames the map
// and gives four fields, as in a large promoted diagram whose steps do
// much.
func busyDiagram(t testing.TB, locals int) []byte {
	t.Helper()
	free := func(name string) map[string]any { return map[string]any{"kind": "free", "name": name} }
	primed := func(name string) map[string]any { return map[string]any{"kind": "free", "name": name, "primed": true} }
	entry := func(m map[string]any) map[string]any {
		return map[string]any{"kind": "index", "map": m, "key": free("k")}
	}
	field := func(m map[string]any, f string) map[string]any {
		return map[string]any{"kind": "field", "name": f, "of": entry(m)}
	}
	at := func(m map[string]any, s string) map[string]any {
		return map[string]any{"kind": "builtin", "op": "at", "state": s, "args": []any{entry(m)}}
	}
	eq := func(a, b any) map[string]any {
		return map[string]any{"kind": "atom", "function": "$_0 == $_1", "holes": []int{0, 1}, "primed": []bool{true, false},
			"pieces": []string{"", " == ", ""}, "text": []string{"", " == ", ""}, "args": []any{a, b}}
	}
	zero := func(a any) map[string]any {
		return map[string]any{"kind": "atom", "function": "$_0 == 0", "holes": []int{0}, "primed": []bool{true},
			"pieces": []string{"", " == 0"}, "text": []string{"", " == 0"}, "args": []any{a}}
	}
	frame := map[string]any{"kind": "builtin", "op": "frame", "args": []any{primed("cs"), free("cs"), free("k")}}
	local := func(i int) string { return fmt.Sprintf("s%d", i) }
	fields := []string{"a", "b", "c", "d"}
	makePost := []any{frame, at(primed("cs"), local(0))}
	for _, f := range fields {
		makePost = append(makePost, zero(field(primed("cs"), f)))
	}
	channels := map[string]any{"make": []string{"K"}}
	edges := []any{map[string]any{
		"src": "running", "dst": "running", "channel": "make", "fields": []any{map[string]any{"dir": "?", "name": "k"}}, "label": "make?k", "line": 0,
		"guard": []any{map[string]any{"kind": "builtin", "op": "notin", "args": []any{free("k"), free("cs")}}},
		"post":  makePost,
	}}
	var vars []any
	for _, f := range fields {
		vars = append(vars, map[string]any{"name": f, "type": "N"})
	}
	stateVars := map[string]any{"none": []any{}}
	states := []string{"none"}
	for i := range locals {
		states = append(states, local(i))
		stateVars[local(i)] = vars
		step := fmt.Sprintf("step%d", i)
		channels[step] = []string{"K", "X", "X"}
		pairs := map[string]any{"kind": "builtin", "op": "inputs", "function": "Pairs", "inputs": 1, "args": []any{field(free("cs"), "a"), free("x"), free("y")}}
		edges = append(edges, map[string]any{
			"src": "running", "dst": "running", "channel": step,
			"fields": []any{map[string]any{"dir": "?", "name": "k"}, map[string]any{"dir": "?", "name": "x"}, map[string]any{"dir": "?", "name": "y"}},
			"label":  step + "?k?x?y", "line": 0,
			"guard":  []any{at(free("cs"), local(i)), pairs},
			"post": []any{frame, at(primed("cs"), local((i+1)%locals)),
				eq(field(primed("cs"), "a"), free("x")), eq(field(primed("cs"), "b"), free("y")),
				eq(field(primed("cs"), "c"), field(free("cs"), "c")), eq(field(primed("cs"), "d"), field(free("cs"), "d"))},
		})
	}
	d := map[string]any{
		"version": 3, "name": "busy", "states": []string{"running"}, "labels": map[string]any{},
		"vars":     map[string]any{"running": []any{map[string]any{"name": "cs", "type": "K ⇸ Cell"}}},
		"channels": channels, "init": "running", "init_line": 0,
		"init_post": []any{map[string]any{"kind": "builtin", "op": "empty", "args": []any{primed("cs")}}},
		"edges":     edges, "ends": []any{}, "assumes": []any{},
		"families": []any{map[string]any{"map": "cs", "key": "k", "key_type": "K", "init": "none", "states": states, "vars": stateVars}},
	}
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// BenchmarkRunBusy walks the busy diagram up to 3000 states: most of
// what it tries is built and passes the guard, and each step solves a
// post that frames the map.
func BenchmarkRunBusy(b *testing.B) {
	m, err := explore.Load(busyDiagram(b, 3))
	if err != nil {
		b.Fatal(err)
	}
	side := sideProcess(b, busyChecks)
	checks, err := side.Checks()
	if err != nil {
		b.Fatal(err)
	}
	sideOf := kept(side)
	for _, stats := range []bool{false, true} {
		b.Run(fmt.Sprintf("stats %v", stats), func(b *testing.B) {
			var r *explore.Result
			for b.Loop() {
				if r, err = explore.Run(m, checks, sideOf(), explore.Options{MaxStates: 3000, Stats: stats}); err != nil {
					b.Fatal(err)
				}
			}
			b.ReportMetric(float64(r.States), "states")
			if stats {
				var total explore.EdgeStats
				for _, s := range r.Stats {
					total.Tried += s.Tried
					total.Pruned += s.Pruned
					total.GuardEvaluated += s.GuardEvaluated
					total.Successors += s.Successors
				}
				b.ReportMetric(float64(total.Tried-total.Pruned), "built")
				b.ReportMetric(float64(total.GuardEvaluated), "guard_evaluated")
				b.ReportMetric(float64(total.Successors), "successors")
			}
		})
	}
}
