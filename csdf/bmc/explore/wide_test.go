package explore_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v12/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v12/csdf/bmc/value"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

// wideChecks is the checks module of the diagrams wideDiagram writes.
const wideChecks = "csdf/bmc/explore/testdata/wide/wide_checks.py"

// wideDiagram is the diagram JSON, as csdfpromote writes it, of the map
// cs of the instances of K, each made at the local state s0 and stepping
// from s<i> to s<i+1>, around locals local states, drawing its count from
// the input function Next; and, from each local state, dead edges whose
// guards never hold: of the fields k, x and y, the control state of cs[k]
// tested, and an atom or the input function Never that no x passes. Most
// of what a walk of it tries is pruned, as in a large promoted diagram.
func wideDiagram(t testing.TB, locals, dead int) []byte {
	t.Helper()
	free := func(name string) map[string]any { return map[string]any{"kind": "free", "name": name} }
	primed := func(name string) map[string]any { return map[string]any{"kind": "free", "name": name, "primed": true} }
	entry := func(m map[string]any) map[string]any {
		return map[string]any{"kind": "index", "map": m, "key": free("k")}
	}
	count := func(m map[string]any) map[string]any {
		return map[string]any{"kind": "field", "name": "n", "of": entry(m)}
	}
	at := func(m map[string]any, s string) map[string]any {
		return map[string]any{"kind": "builtin", "op": "at", "state": s, "args": []any{entry(m)}}
	}
	atom := func(function string, holes []int, primed []bool, pieces []string, args ...any) map[string]any {
		return map[string]any{"kind": "atom", "function": function, "holes": holes, "primed": primed, "pieces": pieces, "text": pieces, "args": args}
	}
	inputs := func(function string) map[string]any {
		return map[string]any{"kind": "builtin", "op": "inputs", "function": function, "inputs": 1, "args": []any{count(free("cs")), free("x")}}
	}
	frame := map[string]any{"kind": "builtin", "op": "frame", "args": []any{primed("cs"), free("cs"), free("k")}}
	local := func(i int) string { return fmt.Sprintf("s%d", i) }
	kx := []any{map[string]any{"dir": "?", "name": "k"}, map[string]any{"dir": "?", "name": "x"}}
	kxy := append(slices.Clone(kx), map[string]any{"dir": "?", "name": "y"})
	channels := map[string]any{"make": []string{"K"}}
	edges := []any{map[string]any{
		"src": "running", "dst": "running", "channel": "make", "fields": []any{map[string]any{"dir": "?", "name": "k"}}, "label": "make?k", "line": 0,
		"guard": []any{map[string]any{"kind": "builtin", "op": "notin", "args": []any{free("k"), free("cs")}}},
		"post":  []any{frame, at(primed("cs"), local(0)), atom("$_0 == 0", []int{0}, []bool{true}, []string{"", " == 0"}, count(primed("cs")))},
	}}
	stateVars := map[string]any{"none": []any{}}
	states := []string{"none"}
	for i := range locals {
		states = append(states, local(i))
		stateVars[local(i)] = []any{map[string]any{"name": "n", "type": "N"}}
		step := fmt.Sprintf("step%d", i)
		channels[step] = []string{"K", "X"}
		edges = append(edges, map[string]any{
			"src": "running", "dst": "running", "channel": step, "fields": kx, "label": step + "?k?x", "line": 0,
			"guard": []any{at(free("cs"), local(i)), inputs("Next")},
			"post":  []any{frame, at(primed("cs"), local((i+1)%locals)), atom("$_0 == $_1", []int{0, 1}, []bool{true, false}, []string{"", " == ", ""}, count(primed("cs")), free("x"))},
		})
		for j := range dead {
			name := fmt.Sprintf("dead%d_%d", i, j)
			channels[name] = []string{"K", "X", "Y"}
			never := atom("$_0 > 100", []int{0}, []bool{false}, []string{"", " > 100"}, free("x"))
			var guard []any
			switch j % 4 {
			case 0:
				guard = []any{at(free("cs"), local(i)), never}
			case 1:
				guard = []any{at(free("cs"), local(i)), inputs("Never")}
			case 2:
				guard = []any{never, at(free("cs"), local(i))}
			case 3:
				guard = []any{at(free("cs"), local(i)), atom("$_0 > $_1 + 9", []int{0, 1}, []bool{false, false}, []string{"", " > ", " + 9"}, free("x"), count(free("cs")))}
			}
			edges = append(edges, map[string]any{
				"src": "running", "dst": "running", "channel": name, "fields": kxy, "label": name + "?k?x?y", "line": 0, "guard": guard,
				"post": []any{frame, at(primed("cs"), local(i)), atom("$_0 == $_1", []int{0, 1}, []bool{true, false}, []string{"", " == ", ""}, count(primed("cs")), count(free("cs")))},
			})
		}
	}
	d := map[string]any{
		"version": 3, "name": "wide", "states": []string{"running"}, "labels": map[string]any{},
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

func TestRunWalksTheWideDiagramAsCsdfbmcWalksIt(t *testing.T) {
	for _, stats := range []bool{false, true} {
		t.Run(fmt.Sprintf("stats %v", stats), func(t *testing.T) {
			// Setup
			python(t)
			diagram := wideDiagram(t, 4, 4)
			ex := example{checks: wideChecks}
			var flags []string
			if stats {
				flags = []string{"--stats"}
			}
			want := pythonOutcome(t, diagram, ex, flags...)

			// Execute
			got := goOutcome(t, diagram, ex, explore.Options{Stats: stats}, false)

			// Assert
			t.Logf("%d states, %d deadlocks", got.States, len(got.Deadlocks))
			if d := cmp.Diff(want, got, cmpopts.EquateEmpty()); d != "" {
				t.Errorf("(-csdfbmc +explore):\n%s", d)
			}
		})
	}
}

func TestRunSaysWhatEachKindOfPruningStepDropped(t *testing.T) {
	// Setup
	python(t)
	diagram := wideDiagram(t, 4, 4)

	// Execute
	got := goOutcome(t, diagram, example{checks: wideChecks}, explore.Options{Stats: true}, false)

	// Assert: every value pruned is counted once, by one kind; the dead
	// edges are dropped as a whole at the states with no instance at
	// their local state, and @at rejects the instances elsewhere.
	kinds := map[string]int{}
	for _, s := range got.Stats {
		sum := 0
		for k, n := range s.PrunedBy {
			sum += n
			kinds[k] += n
		}
		if sum != s.Pruned {
			t.Errorf("%s: pruned %d, by kind %v", s.Edge, s.Pruned, s.PrunedBy)
		}
	}
	t.Logf("pruned by kind: %v", kinds)
	for _, k := range []string{explore.PrunedEdge, "at", "atom"} {
		if kinds[k] == 0 {
			t.Errorf("nothing pruned by %s: %v", k, kinds)
		}
	}
}

// inputsCounted is a side that counts the requests for the valuations
// of an input function.
type inputsCounted struct {
	explore.Side
	asked int
}

func (c *inputsCounted) Inputs(fn string, values [][]*value.Value) ([][][]*value.Value, error) {
	c.asked++
	return c.Side.Inputs(fn, values)
}

func TestRunAsksNoInputFunctionOfADeadEdge(t *testing.T) {
	// Setup: at the start state no instance is at s0, so every edge from
	// s0 is dead.
	python(t)
	m, err := explore.Load(wideDiagram(t, 1, 2))
	if err != nil {
		t.Fatal(err)
	}
	process := sideProcess(t, wideChecks)
	checks, err := process.Checks()
	if err != nil {
		t.Fatal(err)
	}
	side := &inputsCounted{Side: explore.Cached(process)}

	// Execute
	got, err := explore.Run(m, checks, side, explore.Options{MaxStates: 1, Stats: true})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if side.asked != 0 {
		t.Errorf("an input function asked %d times, want 0", side.asked)
	}
	tests := map[string]struct {
		edge string
		want int
	}{
		"no input function, each value of k, x and y dropped": {edge: "dead0_0?k?x?y", want: 3 * 10 * 3},
		"an input function, no valuation to drop":             {edge: "dead0_1?k?x?y", want: 0},
		"an input function giving x, none to drop":            {edge: "step0?k?x", want: 0},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			i := slices.IndexFunc(got.Stats, func(s explore.EdgeStats) bool { return strings.Contains(s.Edge, " : "+tc.edge+" ") })
			if i < 0 {
				t.Fatalf("no stats of %s", tc.edge)
			}
			if n := got.Stats[i].PrunedBy[explore.PrunedEdge]; n != tc.want {
				t.Errorf("pruned by %s %d, want %d", explore.PrunedEdge, n, tc.want)
			}
		})
	}
}

// BenchmarkRunWide walks a diagram of about a thousand edges whose
// guards mostly never hold, its atoms kept after the first walk, so that
// what is measured is the walk: building, pruning and dropping the values
// of the fields.
func BenchmarkRunWide(b *testing.B) {
	m, err := explore.Load(wideDiagram(b, 9, 110))
	if err != nil {
		b.Fatal(err)
	}
	side := sideProcess(b, wideChecks)
	checks, err := side.Checks()
	if err != nil {
		b.Fatal(err)
	}
	sideOf := kept(side)
	for _, stats := range []bool{false, true} {
		b.Run(fmt.Sprintf("stats %v", stats), func(b *testing.B) {
			var r *explore.Result
			for b.Loop() {
				if r, err = explore.Run(m, checks, sideOf(), explore.Options{MaxStates: explore.DefaultMaxStates, Stats: stats}); err != nil {
					b.Fatal(err)
				}
			}
			b.ReportMetric(float64(r.States), "states")
			var total explore.EdgeStats
			for _, s := range r.Stats {
				total.Tried += s.Tried
				total.Pruned += s.Pruned
				total.GuardEvaluated += s.GuardEvaluated
				total.Successors += s.Successors
			}
			if stats {
				b.ReportMetric(float64(total.Tried), "tried")
				b.ReportMetric(float64(total.Pruned), "pruned")
				b.ReportMetric(float64(total.GuardEvaluated), "guard_evaluated")
				b.ReportMetric(float64(total.Successors), "successors")
			}
		})
	}
}
