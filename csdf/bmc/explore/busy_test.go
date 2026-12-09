package explore_test

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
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
	eq := func(a, b any) map[string]any {
		return atom("$_0 == $_1", []int{0, 1}, []bool{true, false}, []string{"", " == ", ""}, a, b)
	}
	zero := func(a any) map[string]any { return atom("$_0 == 0", []int{0}, []bool{true}, []string{"", " == 0"}, a) }
	local := func(i int) string { return fmt.Sprintf("s%d", i) }
	fields := []string{"a", "b", "c", "d"}
	var makePost []any
	for _, f := range fields {
		makePost = append(makePost, zero(fieldOf(primed("cs"), f)))
	}
	var vars []any
	for _, f := range fields {
		vars = append(vars, map[string]any{"name": f, "type": "N"})
	}
	channels := map[string]any{}
	stateVars := map[string]any{}
	var states []string
	var edges []any
	for i := range locals {
		states = append(states, local(i))
		stateVars[local(i)] = vars
		step := fmt.Sprintf("step%d", i)
		channels[step] = []string{"K", "X", "X"}
		pairs := map[string]any{"kind": "builtin", "op": "inputs", "function": "Pairs", "inputs": 1, "args": []any{fieldOf(free("cs"), "a"), free("x"), free("y")}}
		edges = append(edges, map[string]any{
			"src": "running", "dst": "running", "channel": step, "fields": received("k", "x", "y"), "label": step + "?k?x?y", "drawn": []any{},
			"guard": []any{at(free("cs"), local(i)), pairs},
			"post": []any{framed, at(primed("cs"), local((i+1)%locals)),
				eq(fieldOf(primed("cs"), "a"), free("x")), eq(fieldOf(primed("cs"), "b"), free("y")),
				eq(fieldOf(primed("cs"), "c"), fieldOf(free("cs"), "c")), eq(fieldOf(primed("cs"), "d"), fieldOf(free("cs"), "d"))},
		})
	}
	return promotedDiagram(t, "busy", states, stateVars, channels, makeEdge(makePost...), edges...)
}

func TestRunWalksTheBusyDiagram(t *testing.T) {
	testCases := map[string]struct {
		Locals         int
		Stats          bool
		WantStates     int
		WantSuccessors int // summed over the edges, counted only with Stats
		WantPruned     int // summed over the kinds and edges, counted only with Stats
	}{
		"one local state":                {Locals: 1, WantStates: 3000},
		"one local state, with stats":    {Locals: 1, Stats: true, WantStates: 3000, WantSuccessors: 68504},
		"three local states":             {Locals: 3, WantStates: 3000},
		"three local states, with stats": {Locals: 3, Stats: true, WantStates: 3000, WantSuccessors: 60692},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			// Setup
			python(t)
			m, err := explore.Load(bytes.NewReader(busyDiagram(t, tc.Locals)))
			if err != nil {
				t.Fatal(err)
			}
			side := sideProcess(t, busyChecks)
			checks, err := side.Checks()
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			got, err := explore.Run(m, checks, explore.Cached(side), explore.Options{MaxStates: 3000, Stats: tc.Stats})

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			successors, pruned := 0, 0
			for _, s := range got.Stats {
				successors += s.Successors
				for _, n := range s.PrunedBy {
					pruned += n
				}
			}
			if got.States != tc.WantStates || successors != tc.WantSuccessors || pruned != tc.WantPruned {
				t.Errorf("got %d states, %d successors, %d pruned; want %d, %d, %d",
					got.States, successors, pruned, tc.WantStates, tc.WantSuccessors, tc.WantPruned)
			}
		})
	}
}

// BenchmarkRunBusy walks the busy diagram up to 3000 states: most of
// what it tries is built and passes the guard, and each step solves a
// post that frames the map.
func BenchmarkRunBusy(b *testing.B) {
	m, err := explore.Load(bytes.NewReader(busyDiagram(b, 3)))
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
			var r *report.Result
			for b.Loop() {
				if r, err = explore.Run(m, checks, sideOf(), explore.Options{MaxStates: 3000, Stats: stats}); err != nil {
					b.Fatal(err)
				}
			}
			b.ReportMetric(float64(r.States), "states")
			if stats {
				var total report.EdgeStats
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
