package godriver

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/google/go-cmp/cmp"
)

// pair is a pair of a labelled graph: the index of its edge, -1 for ✓,
// the values of its fields and the control state after it.
type pair struct {
	edge   int
	values []*value.Value
	next   string
}

// labelled is a model of control states alone with the part of the edge
// labels: its edges by index and the pairs out of each control state.
type labelled struct {
	initial []string
	edges   []model.Edge
	pairs   map[string][]pair
}

func (g *labelled) Ghosts() []string { return nil }

func (g *labelled) Initial() ([]model.State, error) {
	var out []model.State
	for _, c := range g.initial {
		out = append(out, state(c))
	}
	return out, nil
}

func (g *labelled) Transitions(s model.State) ([]model.Transition, error) {
	ls, _ := g.LabelledTransitions(s)
	var out []model.Transition
	for _, l := range ls {
		out = append(out, l.Transition)
	}
	return out, nil
}

func (g *labelled) Inputs(model.State, string) ([][]*value.Value, error) { return nil, nil }

func (g *labelled) Edges() []model.Edge { return g.edges }

func (g *labelled) LabelledTransitions(s model.State) ([]model.Labelled, error) {
	var out []model.Labelled
	for _, p := range g.pairs[s.Control] {
		if p.edge < 0 {
			out = append(out, model.Labelled{Transition: model.Transition{Event: model.Tick, Next: model.Terminated}, Edge: -1})
			continue
		}
		e := g.edges[p.edge]
		event := e.Channel
		if e.Channel == "tau" {
			event = model.Tau
		}
		out = append(out, model.Labelled{Transition: model.Transition{Event: event, Next: state(p.next)}, Edge: p.edge, Values: p.values})
	}
	return out, nil
}

// diamond is s0 -a-> s1 -c-> s3, s0 -b-> s2 -d-> s3, s3 -τ-> s4 and
// s3 -put?x!y-> s3, ending at s4, and an edge from a state never reached.
func diamond() *labelled {
	return &labelled{
		initial: []string{"s0"},
		edges: []model.Edge{
			{Channel: "a"}, {Channel: "b"}, {Channel: "c"}, {Channel: "d"}, {Channel: "tau"},
			{Channel: "put", Fields: []model.Field{{Name: "x"}, {Name: "y", Send: true}}},
			{Channel: "never"},
		},
		pairs: map[string][]pair{
			"s0": {{edge: 0, next: "s1"}, {edge: 1, next: "s2"}},
			"s1": {{edge: 2, next: "s3"}},
			"s2": {{edge: 3, next: "s3"}},
			"s3": {{edge: 4, next: "s4"}, {edge: 5, values: []*value.Value{value.Int(1), value.String("a?b")}, next: "s3"}},
			"s4": {{edge: -1}},
		},
	}
}

func readFiles(t *testing.T, dir string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, e := range entries {
		bs, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		out[e.Name()] = string(bs)
	}
	return out
}

func TestWitnessWritesAShortestTracePerEdgeAndEnd(t *testing.T) {
	// Setup
	dir := filepath.Join(t.TempDir(), "w")

	// Execute
	status, stdout, stderr := run([]string{"--witness", dir}, diamond(), model.Needs{})

	// Verify: the tie of c and d broken by the order of exploration, the
	// field sent whose value holds ? written by its name, τ left out.
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr %q", status, stderr)
	}
	want := map[string]string{
		"start.tsv":  "event\n",
		"edge-0.tsv": "event\na\n",
		"edge-1.tsv": "event\nb\n",
		"edge-2.tsv": "event\na\nc\n",
		"edge-3.tsv": "event\nb\nd\n",
		"edge-4.tsv": "event\na\nc\n",
		"edge-5.tsv": "event\na\nc\nput?1!y\n",
		"end-s4.tsv": "event\na\nc\n",
	}
	if diff := cmp.Diff(want, readFiles(t, dir)); diff != "" {
		t.Errorf("files (-want +got):\n%s", diff)
	}
	var paths []string
	for _, n := range []string{"start.tsv", "edge-0.tsv", "edge-1.tsv", "edge-2.tsv", "edge-3.tsv", "edge-4.tsv", "edge-5.tsv", "end-s4.tsv"} {
		paths = append(paths, filepath.Join(dir, n))
	}
	if diff := cmp.Diff("path\n"+strings.Join(paths, "\n")+"\n", stdout); diff != "" {
		t.Errorf("stdout (-want +got):\n%s", diff)
	}
	if want := "warning: edge #6 (never) has no witness among the states explored\n"; stderr != want {
		t.Errorf("stderr = %q, want %q", stderr, want)
	}
}

func TestWitnessSaysTheBoundLeftEdgesOut(t *testing.T) {
	// Setup
	dir := t.TempDir()

	// Execute
	status, _, stderr := run([]string{"--witness", dir, "--max-states", "2"}, diamond(), model.Needs{})

	// Verify: s0 and s1 explored; the edges out of s2 and beyond are not.
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr %q", status, stderr)
	}
	got := readFiles(t, dir)
	if _, ok := got["edge-2.tsv"]; !ok {
		t.Errorf("no witness of the edge out of s1: %v", got)
	}
	if _, ok := got["edge-3.tsv"]; ok {
		t.Errorf("a witness of the edge out of s2, beyond the bound: %v", got)
	}
	if !strings.Contains(stderr, "edge #3 (d) has no witness among the states explored, --max-states 2 leaving states out") {
		t.Errorf("stderr = %q", stderr)
	}
}

func TestWitnessIsAlikeWithAnyJobs(t *testing.T) {
	// Setup
	one, four := t.TempDir(), t.TempDir()
	run([]string{"--witness", one}, diamond(), model.Needs{})

	// Execute
	run([]string{"--witness", four, "--jobs", "4"}, diamond(), model.Needs{})

	// Verify
	if diff := cmp.Diff(readFiles(t, one), readFiles(t, four)); diff != "" {
		t.Errorf("files (-jobs 1 +jobs 4):\n%s", diff)
	}
}

func TestWitnessRefusesWhatItCannotDo(t *testing.T) {
	full := t.TempDir()
	if err := os.WriteFile(filepath.Join(full, "x"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	tests := map[string]struct {
		model model.Model
		dir   string
		want  string
	}{
		"no edge labels":        {model: chain(2), dir: t.TempDir(), want: "--witness: the model has no part of the edge labels"},
		"a directory not empty": {model: diamond(), dir: full, want: "is not empty"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			status, stdout, stderr := run([]string{"--witness", tc.dir}, tc.model, model.Needs{})

			// Verify
			if status != 2 || stdout != "" || !strings.Contains(stderr, tc.want) {
				t.Errorf("status %d, stdout %q, stderr %q; want 2, nothing written and %q", status, stdout, stderr, tc.want)
			}
		})
	}
}
