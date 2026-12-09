package witness

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model/modeltest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/google/go-cmp/cmp"
)

// diamond is s0 -a-> s1 -c-> s3, s0 -b-> s2 -d-> s3, s3 -τ-> s4 and
// s3 -put?x!y-> s3 with the values put gives, ending at s4, and an edge
// from a state never reached: s4 is entered by τ, which ✓ follows.
func diamond(put ...*value.Value) *modeltest.Graph {
	return &modeltest.Graph{
		Starts: []string{"s0"},
		Labels: []model.Edge{
			{Channel: "a"}, {Channel: "b"}, {Channel: "c"}, {Channel: "d"}, {Channel: "tau"},
			{Channel: "put", Fields: []model.Field{{Name: "x"}, {Name: "y", Send: true}}},
			{Channel: "never"},
		},
		Pairs: map[string][]modeltest.Pair{
			"s0": {{Edge: 0, Next: "s1"}, {Edge: 1, Next: "s2"}},
			"s1": {{Edge: 2, Next: "s3"}},
			"s2": {{Edge: 3, Next: "s3"}},
			"s3": {{Edge: 4, Next: "s4"}, {Edge: 5, Values: put, Next: "s3"}},
			"s4": {modeltest.End},
		},
	}
}

// tauFirst is s0 -τ-> s1 -τ-> s2 -a-> s3, ending at s3.
func tauFirst() *modeltest.Graph {
	return &modeltest.Graph{
		Starts: []string{"s0"},
		Labels: []model.Edge{{Channel: "tau"}, {Channel: "tau"}, {Channel: "a"}},
		Pairs: map[string][]modeltest.Pair{
			"s0": {{Edge: 0, Next: "s1"}},
			"s1": {{Edge: 1, Next: "s2"}},
			"s2": {{Edge: 2, Next: "s3"}},
			"s3": {modeltest.End},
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
		"start.tsv":  "csdf-trace\t2\nevent\n",
		"edge-0.tsv": "csdf-trace\t2\nevent\na\n",
		"edge-1.tsv": "csdf-trace\t2\nevent\nb\n",
		"edge-2.tsv": "csdf-trace\t2\nevent\na\nc\n",
		"edge-3.tsv": "csdf-trace\t2\nevent\nb\nd\n",
		"edge-4.tsv": "csdf-trace\t2\nevent\na\nc\n✓\n",
		"edge-5.tsv": "csdf-trace\t2\nevent\na\nc\nput?1!b\n",
		"end-s4.tsv": "csdf-trace\t2\nevent\na\nc\n✓\n",
	}
	allOrder := []string{"start.tsv", "edge-0.tsv", "edge-1.tsv", "edge-2.tsv", "edge-3.tsv", "edge-4.tsv", "edge-5.tsv", "end-s4.tsv"}
	diamondWarnings := []string{
		"warning: edge #6 (never) has no witness among the states explored",
	}
	tests := map[string]struct {
		model     *modeltest.Graph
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
			want:      map[string]string{"start.tsv": "csdf-trace\t2\nevent\n", "edge-0.tsv": "csdf-trace\t2\nevent\na\n", "edge-1.tsv": "csdf-trace\t2\nevent\nb\n", "edge-2.tsv": "csdf-trace\t2\nevent\na\nc\n"},
			wantOrder: []string{"start.tsv", "edge-0.tsv", "edge-1.tsv", "edge-2.tsv"},
			wantWarnings: []string{
				"warning: edge #3 (d) has no witness among the states explored, --max-states 2 leaving states out",
				"warning: edge #4 (tau) has no witness among the states explored, --max-states 2 leaving states out",
				"warning: edge #5 (put?x!y) has no witness among the states explored, --max-states 2 leaving states out",
				"warning: edge #6 (never) has no witness among the states explored, --max-states 2 leaving states out",
			}},
		"a witness of τ going on to the visible event after it, an end ending in ✓": {model: tauFirst(), maxStates: 100, jobs: 1,
			want:         map[string]string{"start.tsv": "csdf-trace\t2\nevent\n", "edge-0.tsv": "csdf-trace\t2\nevent\na\n", "edge-1.tsv": "csdf-trace\t2\nevent\na\n", "edge-2.tsv": "csdf-trace\t2\nevent\na\n", "end-s3.tsv": "csdf-trace\t2\nevent\na\n✓\n"},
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
			w, err := Search(t.Context(), tc.model, tc.maxStates, tc.jobs)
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
		model   *modeltest.Graph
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
			_, err := Search(t.Context(), tc.model, maxStates, jobs)

			// Verify
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("err = %v, want %q", err, tc.wantErr)
			}
		})
	}
}
