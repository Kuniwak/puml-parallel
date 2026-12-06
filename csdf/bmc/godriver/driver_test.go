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

// gated is a graph with the part of the environment: the model in which
// the function "open" has a value is open's graph by that value.
type gated struct {
	*graph
	open map[bool]*graph
}

func (g *gated) WithEnvironment(env map[string]bool) (model.Model, error) {
	return g.open[env["open"]], nil
}

// reduced is a graph whose diagram a pass removed variables from.
type reduced struct {
	*graph
	removed map[string][]string
}

func (r *reduced) Removed() map[string][]string { return r.removed }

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

// ending is g with ✓ at s1.
func ending(g *graph) *graph {
	g.pairs["s1"] = [][2]string{{model.Tick, ""}}
	return g
}

// reportOf is csdfirbmc's JSON report of the findings given, of no ghost.
func reportOf(states int, truncated bool, bound int, deadlocks, boundReached, violations string) string {
	return fmt.Sprintf(`{"states": %d, "truncated": %t, "bound": %d, "deadlocks": [%s], "bound_reached": [%s], "violations": [%s], "left_out": [], "reductions": []}`+"\n",
		states, truncated, bound, deadlocks, boundReached, violations)
}

func TestMainReportsWhatItFindsAsCsdfirbmcJSONDoes(t *testing.T) {
	tests := map[string]struct {
		args       []string
		model      model.Model
		needs      model.Needs
		wantStatus int
		want       string
	}{
		"a deadlock": {model: chain(2), wantStatus: 1,
			want: reportOf(2, false, 100000, `{"at": {"state": "s1", "values": []}, "trace": ["e0"]}`, "", "")},
		"a state with ✓, no deadlock": {model: ending(chain(2)), wantStatus: 0,
			want: reportOf(2, false, 100000, "", "", "")},
		"the states up to the bound": {args: []string{"--max-states", "2"}, model: ending(chain(2)), wantStatus: 0,
			want: reportOf(2, false, 2, "", "", "")},
		"the states beyond the bound left out": {args: []string{"--max-states", "3"}, model: chain(10), wantStatus: 0,
			want: reportOf(3, true, 3, "", "", "")},
		"an invariant broken": {model: &checked{graph: ending(chain(2)), broken: map[string][]string{"s0": {"p"}}}, needs: model.Needs{Invariants: true}, wantStatus: 1,
			want: reportOf(2, false, 100000, "", "", `{"invariant": "p", "at": {"state": "s0", "values": []}, "trace": []}`)},
		"a bound told from a deadlock by a value beyond the sample": {model: &sampled{graph: chain(2), witness: map[string]string{"s1": "e(x=9)"}}, needs: model.Needs{BeyondSample: true}, wantStatus: 0,
			want: reportOf(2, false, 100000, "", `{"witness": "e(x=9)", "at": {"state": "s1", "values": []}, "trace": ["e0"]}`, "")},
		"what a pass removed": {model: &reduced{graph: ending(chain(2)), removed: map[string][]string{"csdfircone": {"k"}}}, wantStatus: 0,
			want: strings.Replace(reportOf(2, false, 100000, "", "", ""), `"left_out": []`, `"left_out": [], "removed": {"csdfircone": ["k"]}`, 1)},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			status, stdout, stderr := run(tc.args, tc.model, tc.needs)

			// Verify
			if status != tc.wantStatus {
				t.Errorf("status = %d, want %d; stderr %q", status, tc.wantStatus, stderr)
			}
			if diff := cmp.Diff(tc.want, stdout); diff != "" {
				t.Errorf("report (-want +got):\n%s", diff)
			}
		})
	}
}

func TestMainExploresTheModelInWhichTheEnvironmentHasTheValuesEnvGives(t *testing.T) {
	// Setup: closed, the chain ends at s1; open, s1 is stuck.
	m := &gated{graph: chain(1), open: map[bool]*graph{false: ending(chain(2)), true: chain(2)}}
	needs := model.Needs{Declared: []string{"open"}, LeftToEnv: []string{"open"}}

	// Execute
	status, stdout, stderr := run([]string{"--env", "open=true"}, m, needs)

	// Verify
	if status != 1 {
		t.Errorf("status = %d, want 1; stderr %q", status, stderr)
	}
	want := reportOf(2, false, 100000, `{"at": {"state": "s1", "values": []}, "trace": ["e0"]}`, "", "")
	if diff := cmp.Diff(want, stdout); diff != "" {
		t.Errorf("report (-want +got):\n%s", diff)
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

func TestMainSelectsTheWitnessSearchByWitnessInAnyFormBeforeTheEndOfTheOptions(t *testing.T) {
	tests := map[string]struct {
		args []string
		want bool
	}{
		"--witness DIR":           {args: []string{"--jobs", "2", "--witness", "w"}, want: true},
		"-witness=DIR":            {args: []string{"-witness=w"}, want: true},
		"no --witness":            {args: []string{"--max-states", "9"}, want: false},
		"--witness after the end": {args: []string{"--", "--witness", "w"}, want: false},
		"an option named alike":   {args: []string{"--witnesses"}, want: false},
		"three dashes":            {args: []string{"---witness", "w"}, want: false},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := givesWitness(tc.args)

			// Verify
			if got != tc.want {
				t.Errorf("givesWitness(%q) = %t, want %t", tc.args, got, tc.want)
			}
		})
	}
}

func TestMainRefusesWhatItCannotDo(t *testing.T) {
	tests := map[string]struct {
		args  []string
		needs model.Needs
		want  string
	}{
		"--cone":     {args: []string{"--cone"}, want: "--cone: the driver takes no cone of influence; remove the variables outside it from the diagram first with csdfircone CHECKS < DIAGRAM.json"},
		"--por":      {args: []string{"--por"}, want: "--por: the driver does not support it yet"},
		"--symmetry": {args: []string{"--symmetry"}, want: "--symmetry: the driver does not support it yet"},
		"--stats":    {args: []string{"--stats"}, want: "--stats: the driver does not support it yet"},
		"--all":      {args: []string{"--all"}, want: "--all: the driver does not plan to take it"},
		"--first":    {args: []string{"--first"}, want: "--first: the driver does not plan to take it"},
		"--avoid":    {args: []string{"--avoid", "e"}, want: "--avoid: the driver does not plan to take it"},
		"--within":   {args: []string{"--within", "s"}, want: "--within: the driver does not plan to take it"},
		"--progress": {args: []string{"--progress", "1"}, want: "--progress: the driver does not plan to take it"},
		"--checkpoint": {args: []string{"--checkpoint", "f"},
			want: "--checkpoint: the driver does not plan to take it"},
		"--checkpoint-every": {args: []string{"--checkpoint-every", "1"},
			want: "--checkpoint-every: the driver does not plan to take it"},
		"--resume": {args: []string{"--resume", "f"}, want: "--resume: the driver does not plan to take it"},
		"--random-walk": {args: []string{"--random-walk"},
			want: "--random-walk: it is the option of another driver, csdfirbmc's random walk, which no Go driver provides; this driver does not take it"},
		"--seed": {args: []string{"--seed", "1"},
			want: "--seed: it is the option of another driver, csdfirbmc's random walk, which no Go driver provides; this driver does not take it"},
		"a bound not positive": {args: []string{"--max-states", "0"}, want: "--max-states"},
		"no jobs":              {args: []string{"--jobs", "0"}, want: "--jobs"},
		"a diagram":            {args: []string{"d.json"}, want: "d.json"},
		"invariants":           {needs: model.Needs{Invariants: true}, want: "the checks data gives invariants, and the model has no part of the invariants"},
		"a sample":             {needs: model.Needs{BeyondSample: true}, want: "the checks data gives a sample, and the model has no part beyond the sample"},
		"a function left to --env": {args: []string{"--env", "f=true"}, needs: model.Needs{Declared: []string{"f"}, LeftToEnv: []string{"f"}},
			want: "the checks data leaves a function of the environment to --env, and the model has no part of the environment"},
		"--env giving an undeclared function": {args: []string{"--env", "g=true"}, needs: model.Needs{Declared: []string{"f"}},
			want: `the environment gives "g", which the checks module's ENVIRONMENT does not declare`},
		"a function left to --env it does not give": {needs: model.Needs{Declared: []string{"f"}, LeftToEnv: []string{"f"}},
			want: `nothing decides the environment's functions "f"`},
		"--env not NAME=true|false": {args: []string{"--env", "f"}, want: `--env expects NAME=true or NAME=false, not 'f'`},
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

func TestEachDriverRefusesAnOptionNotPlannedSayingThatAlone(t *testing.T) {
	tests := map[string]struct {
		args []string
		want string
	}{
		"the bounded model checker": {args: []string{"--progress", "1"}, want: "--progress: the driver does not plan to take it\n"},
		"the witness search":        {args: []string{"--witness", t.TempDir(), "--first"}, want: "--first: the driver does not plan to take it\n"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			status, stdout, stderr := run(tc.args, &unlabelled{chain(1)}, model.Needs{})

			// Verify
			if status != 2 || stdout != "" || stderr != tc.want {
				t.Errorf("status %d, stdout %q, stderr %q; want 2, nothing and %q", status, stdout, stderr, tc.want)
			}
		})
	}
}
