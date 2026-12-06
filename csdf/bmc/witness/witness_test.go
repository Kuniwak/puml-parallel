package witness

import (
	"bytes"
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

func state(c string) model.State {
	return model.State{Control: c, Values: []*value.Value{}, Ghosts: []*value.Value{}}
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
		out = append(out, model.Labelled{Transition: model.Transition{Event: g.edges[p.edge].Channel, Next: state(p.next)}, Edge: p.edge, Values: p.values})
	}
	return out, nil
}

// diamond is s0 -a-> s1 -c-> s3, s0 -b-> s2 -d-> s3, s3 -τ-> s4 and
// s3 -put?x!y-> s3 with the values put gives, ending at s4, and an edge
// from a state never reached.
func diamond(put ...*value.Value) *labelled {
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
			"s3": {{edge: 4, next: "s4"}, {edge: 5, values: put, next: "s3"}},
			"s4": {{edge: -1}},
		},
	}
}

// tauFirst is s0 -τ-> s1 -τ-> s2 -a-> s3, ending at s3.
func tauFirst() *labelled {
	return &labelled{
		initial: []string{"s0"},
		edges:   []model.Edge{{Channel: "tau"}, {Channel: "tau"}, {Channel: "a"}},
		pairs: map[string][]pair{
			"s0": {{edge: 0, next: "s1"}},
			"s1": {{edge: 1, next: "s2"}},
			"s2": {{edge: 2, next: "s3"}},
			"s3": {{edge: -1}},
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

func TestSearchAndWriteGiveAShortestTracePerEdgeAndEnd(t *testing.T) {
	ok := []*value.Value{value.Int(1), value.String("b")}
	all := map[string]string{
		"start.tsv":  "event\n",
		"edge-0.tsv": "event\na\n",
		"edge-1.tsv": "event\nb\n",
		"edge-2.tsv": "event\na\nc\n",
		"edge-3.tsv": "event\nb\nd\n",
		"edge-5.tsv": "event\na\nc\nput?1!b\n",
	}
	allOrder := []string{"start.tsv", "edge-0.tsv", "edge-1.tsv", "edge-2.tsv", "edge-3.tsv", "edge-5.tsv"}
	diamondWarnings := []string{
		"warning: edge #4 (tau) has no witness: no visible event follows it among the states explored",
		"warning: edge #6 (never) has no witness among the states explored",
		"warning: the end at s4 has no witness: every trace found reaching it takes a tau step last, after which csdfircover traces counts no end",
	}
	tests := map[string]struct {
		model     *labelled
		maxStates int
		jobs      int
		// want are the files and wantOrder the order of their paths on
		// stdout.
		want         map[string]string
		wantOrder    []string
		wantWarnings []string
	}{
		"ties broken by the order of exploration, τ left out": {model: diamond(ok...), maxStates: 100, jobs: 1,
			want: all, wantOrder: allOrder, wantWarnings: diamondWarnings},
		"alike with any jobs": {model: diamond(ok...), maxStates: 100, jobs: 4,
			want: all, wantOrder: allOrder, wantWarnings: diamondWarnings},
		"the edges out of the states beyond the bound left out": {model: diamond(ok...), maxStates: 2, jobs: 1,
			want:      map[string]string{"start.tsv": "event\n", "edge-0.tsv": "event\na\n", "edge-1.tsv": "event\nb\n", "edge-2.tsv": "event\na\nc\n"},
			wantOrder: []string{"start.tsv", "edge-0.tsv", "edge-1.tsv", "edge-2.tsv"},
			wantWarnings: []string{
				"warning: edge #3 (d) has no witness among the states explored, --max-states 2 leaving states out",
				"warning: edge #4 (tau) has no witness among the states explored, --max-states 2 leaving states out",
				"warning: edge #5 (put?x!y) has no witness among the states explored, --max-states 2 leaving states out",
				"warning: edge #6 (never) has no witness among the states explored, --max-states 2 leaving states out",
			}},
		"a witness of τ going on to the visible event after it, an end reached by it": {model: tauFirst(), maxStates: 100, jobs: 1,
			want:         map[string]string{"start.tsv": "event\n", "edge-0.tsv": "event\na\n", "edge-1.tsv": "event\na\n", "edge-2.tsv": "event\na\n", "end-s3.tsv": "event\na\n"},
			wantOrder:    []string{"start.tsv", "edge-0.tsv", "edge-1.tsv", "edge-2.tsv", "end-s3.tsv"},
			wantWarnings: []string{}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			dir := t.TempDir()
			var stdout bytes.Buffer
			list := "path\n"
			for _, n := range tc.wantOrder {
				list += filepath.Join(dir, n) + "\n"
			}

			// Execute
			w, err := Search(tc.model, tc.model, tc.maxStates, tc.jobs)
			if err != nil {
				t.Fatal(err)
			}
			if err := Write(dir, w, &stdout); err != nil {
				t.Fatal(err)
			}
			warnings := w.Warnings(tc.model.Edges(), tc.maxStates)

			// Verify
			if diff := cmp.Diff(tc.want, readFiles(t, dir)); diff != "" {
				t.Errorf("files (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(list, stdout.String()); diff != "" {
				t.Errorf("stdout (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tc.wantWarnings, warnings); diff != "" {
				t.Errorf("warnings (-want +got):\n%s", diff)
			}
		})
	}
}

func TestSearchFailsOnAValueItCannotWrite(t *testing.T) {
	tests := map[string]struct {
		model   *labelled
		wantErr string
	}{
		"a value an event cannot hold": {model: diamond(value.Int(1), value.String("a?b")),
			wantErr: "cannot be written in an event"},
		"fewer values than fields": {model: diamond(value.Int(1)),
			wantErr: "gives 1 values for 2 fields"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			maxStates, jobs := 100, 1

			// Execute
			_, err := Search(tc.model, tc.model, maxStates, jobs)

			// Verify
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("err = %v, want %q", err, tc.wantErr)
			}
		})
	}
}
