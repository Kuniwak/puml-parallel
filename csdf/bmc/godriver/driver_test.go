package godriver

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/google/go-cmp/cmp"
)

// graph is a model of control states alone: its initial states, and the
// pairs out of each, by name.
type graph struct {
	initial []string
	pairs   map[string][][2]string // control -> {event, next}
}

func state(c string) model.State {
	return model.State{Control: c, Values: []*value.Value{}, Ghosts: []*value.Value{}}
}

func (g *graph) Ghosts() []string { return nil }

func (g *graph) Initial() ([]model.State, error) {
	var out []model.State
	for _, c := range g.initial {
		out = append(out, state(c))
	}
	return out, nil
}

func (g *graph) Transitions(s model.State) ([]model.Transition, error) {
	var out []model.Transition
	for _, p := range g.pairs[s.Control] {
		next := state(p[1])
		if p[0] == model.Tick {
			next = model.Terminated
		}
		out = append(out, model.Transition{Event: p[0], Next: next})
	}
	return out, nil
}

func (g *graph) Inputs(model.State, string) ([][]*value.Value, error) { return nil, nil }

// checked is a graph with the part of the invariants: broken says which
// are broken at a control state.
type checked struct {
	*graph
	broken map[string][]string
}

func (c *checked) Broken(s model.State) ([]string, error) { return c.broken[s.Control], nil }

// sampled is a graph with the part beyond the sample: witness says the
// step a value beyond it enables at a control state.
type sampled struct {
	*graph
	witness map[string]string
}

func (s *sampled) Witness(st model.State) (string, error) { return s.witness[st.Control], nil }

// chain is a → b → … of n states, the last stuck.
func chain(n int) *graph {
	g := &graph{initial: []string{"s0"}, pairs: map[string][][2]string{}}
	for i := 0; i+1 < n; i++ {
		g.pairs[fmt.Sprintf("s%d", i)] = [][2]string{{fmt.Sprintf("e%d", i), fmt.Sprintf("s%d", i+1)}}
	}
	return g
}

func run(args []string, m model.Model, needs model.Needs) (int, string, string) {
	var stdout, stderr bytes.Buffer
	status := Main(args, &stdout, &stderr, m, needs)
	return status, stdout.String(), stderr.String()
}

func TestMainReportsADeadlockAsCsdfirbmcJSONDoes(t *testing.T) {
	// Execute
	status, stdout, stderr := run(nil, chain(2), model.Needs{})

	// Verify
	want := `{"states": 2, "truncated": false, "bound": 100000, "deadlocks": [{"at": {"state": "s1", "values": []}, "trace": ["e0"]}], "bound_reached": [], "violations": [], "left_out": [], "reductions": []}` + "\n"
	if status != 1 {
		t.Errorf("status = %d, want 1; stderr %q", status, stderr)
	}
	if diff := cmp.Diff(want, stdout); diff != "" {
		t.Errorf("report (-want +got):\n%s", diff)
	}
}

func TestMainTakesAStateWithTickForNoDeadlock(t *testing.T) {
	// Setup
	g := chain(2)
	g.pairs["s1"] = [][2]string{{model.Tick, ""}}

	// Execute
	status, stdout, _ := run(nil, g, model.Needs{})

	// Verify
	if status != 0 || !strings.Contains(stdout, `"states": 2,`) || !strings.Contains(stdout, `"deadlocks": []`) {
		t.Errorf("status %d, report %q; want 0, two states and no deadlock", status, stdout)
	}
}

func TestMainStopsAddingStatesAtTheBound(t *testing.T) {
	// Execute
	status, stdout, _ := run([]string{"--max-states", "3"}, chain(10), model.Needs{})

	// Verify
	if status != 0 || !strings.Contains(stdout, `{"states": 3, "truncated": true, "bound": 3,`) {
		t.Errorf("status %d, report %q; want 0 and three states truncated", status, stdout)
	}
}

func TestMainReportsAlikeWithAnyJobs(t *testing.T) {
	// Setup: a tree of branching 3, each leaf stuck.
	g := &graph{initial: []string{"r"}, pairs: map[string][][2]string{}}
	var grow func(c string, depth int)
	grow = func(c string, depth int) {
		if depth == 0 {
			return
		}
		for i := range 3 {
			n := fmt.Sprintf("%s.%d", c, i)
			g.pairs[c] = append(g.pairs[c], [2]string{fmt.Sprintf("e%d", i), n})
			grow(n, depth-1)
		}
	}
	grow("r", 4)
	_, want, _ := run(nil, g, model.Needs{})

	// Execute
	status, got, stderr := run([]string{"--jobs", "4"}, g, model.Needs{})

	// Verify
	if status != 1 {
		t.Errorf("status = %d, want 1; stderr %q", status, stderr)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("report with --jobs 4 (-jobs 1 +jobs 4):\n%s", diff)
	}
}

func TestMainReportsTheInvariantsBroken(t *testing.T) {
	// Setup
	m := &checked{graph: chain(2), broken: map[string][]string{"s0": {"p"}}}
	m.pairs["s1"] = [][2]string{{model.Tick, ""}}

	// Execute
	status, stdout, _ := run(nil, m, model.Needs{Invariants: true})

	// Verify
	if want := `"violations": [{"invariant": "p", "at": {"state": "s0", "values": []}, "trace": []}]`; status != 1 || !strings.Contains(stdout, want) {
		t.Errorf("status %d, report %q; want 1 and %s", status, stdout, want)
	}
}

func TestMainTellsABoundFromADeadlockByTheValuesBeyondTheSample(t *testing.T) {
	// Setup
	m := &sampled{graph: chain(2), witness: map[string]string{"s1": "e(x=9)"}}

	// Execute
	status, stdout, _ := run(nil, m, model.Needs{BeyondSample: true})

	// Verify
	if want := `"deadlocks": [], "bound_reached": [{"witness": "e(x=9)", "at": {"state": "s1", "values": []}, "trace": ["e0"]}]`; status != 0 || !strings.Contains(stdout, want) {
		t.Errorf("status %d, report %q; want 0 and %s", status, stdout, want)
	}
}

func TestMainRefusesWhatItCannotDo(t *testing.T) {
	tests := map[string]struct {
		args  []string
		needs model.Needs
		want  string
	}{
		"--cone":               {args: []string{"--cone"}, want: "--cone: the driver does not support it yet"},
		"--por":                {args: []string{"--por"}, want: "--por: the driver does not support it yet"},
		"--symmetry":           {args: []string{"--symmetry"}, want: "--symmetry: the driver does not support it yet"},
		"--stats":              {args: []string{"--stats"}, want: "--stats: the driver does not support it yet"},
		"--env":                {args: []string{"--env", "f=true"}, want: "--env: the driver does not support it yet"},
		"--all":                {args: []string{"--all"}, want: "--all: the driver does not support it yet"},
		"a bound not positive": {args: []string{"--max-states", "0"}, want: "--max-states"},
		"no jobs":              {args: []string{"--jobs", "0"}, want: "--jobs"},
		"a diagram":            {args: []string{"d.json"}, want: "d.json"},
		"invariants":           {needs: model.Needs{Invariants: true}, want: "the checks data gives invariants, and the model has no part of the invariants"},
		"a sample":             {needs: model.Needs{BeyondSample: true}, want: "the checks data gives a sample, and the model has no part beyond the sample"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			status, stdout, stderr := run(tc.args, chain(2), tc.needs)

			// Verify
			if status != 2 || stdout != "" || !strings.Contains(stderr, tc.want) {
				t.Errorf("status %d, stdout %q, stderr %q; want 2, nothing explored and %q", status, stdout, stderr, tc.want)
			}
		})
	}
}
