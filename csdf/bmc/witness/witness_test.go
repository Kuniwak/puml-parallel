package witness

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model/modeltest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/guardtree"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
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
		"start.json":  traceJSON(),
		"edge-0.json": traceJSON("a"),
		"edge-1.json": traceJSON("b"),
		"edge-2.json": traceJSON("a", "c"),
		"edge-3.json": traceJSON("b", "d"),
		"edge-4.json": traceJSON("a", "c", "✓"),
		"edge-5.json": traceJSON("a", "c", `put?1!"b"`),
		"end-s4.json": traceJSON("a", "c", "✓"),
	}
	allOrder := []string{"start.json", "edge-0.json", "edge-1.json", "edge-2.json", "edge-3.json", "edge-4.json", "edge-5.json", "end-s4.json"}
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
			want:      map[string]string{"start.json": traceJSON(), "edge-0.json": traceJSON("a"), "edge-1.json": traceJSON("b"), "edge-2.json": traceJSON("a", "c")},
			wantOrder: []string{"start.json", "edge-0.json", "edge-1.json", "edge-2.json"},
			wantWarnings: []string{
				"warning: edge #3 (d) has no witness among the states explored, --max-states 2 leaving states out",
				"warning: edge #4 (tau) has no witness among the states explored, --max-states 2 leaving states out",
				"warning: edge #5 (put?x!y) has no witness among the states explored, --max-states 2 leaving states out",
				"warning: edge #6 (never) has no witness among the states explored, --max-states 2 leaving states out",
			}},
		"a witness of τ going on to the visible event after it, an end ending in ✓": {model: tauFirst(), maxStates: 100, jobs: 1,
			want:         map[string]string{"start.json": traceJSON(), "edge-0.json": traceJSON("a"), "edge-1.json": traceJSON("a"), "edge-2.json": traceJSON("a"), "end-s3.json": traceJSON("a", "✓")},
			wantOrder:    []string{"start.json", "edge-0.json", "edge-1.json", "edge-2.json", "end-s3.json"},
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

// traceJSON is the trace JSON of events as tracechk.WriteJSON writes it.
func traceJSON(events ...string) string {
	var buf bytes.Buffer
	if err := tracechk.WriteJSON(&buf, tracechk.Trace{Events: events}); err != nil {
		panic(err)
	}
	return buf.String()
}

// guarded is s0 -a-> s1 -c-> s2, ending at s2, and s0 -b-> never taken:
// a of a guard of a leaf, true at s0; b of two, false at s0; c of
// a leaf || another, the first true, the second short-circuited past;
// b's second conjunct, after its false first, not evaluated.
func guarded() *modeltest.Graph {
	leaf := []guardtree.Tree{guardtree.Leaf()}
	values := map[int][]guardtree.Conjunct{0: {guardtree.EvaluatedOf(new(true))}, 1: {guardtree.EvaluatedOf(new(false)), {Status: guardtree.NotEvaluated}}, 2: {guardtree.EvaluatedOf(new(true), nil)}}
	return &modeltest.Graph{
		Starts: []string{"s0"},
		Labels: []model.Edge{
			{Src: "s0", Channel: "a", Guard: leaf},
			{Src: "s0", Channel: "b", Guard: []guardtree.Tree{guardtree.Leaf(), guardtree.Leaf()}},
			{Src: "s1", Channel: "c", Guard: []guardtree.Tree{guardtree.Or(guardtree.Leaf(), guardtree.Leaf())}},
		},
		Pairs: map[string][]modeltest.Pair{
			"s0": {{Edge: 0, Next: "s1"}},
			"s1": {{Edge: 2, Next: "s2"}},
			"s2": {modeltest.End},
		},
		Guards: func(_ context.Context, _ model.State, edge int, _ []*value.Value) ([]guardtree.Conjunct, error) {
			return values[edge], nil
		},
	}
}

func TestSearchAndWriteGiveAShortestTracePerGuardItem(t *testing.T) {
	// Setup
	g := guarded()
	dir := t.TempDir()
	want := map[string]string{
		"start.json":                traceJSON(),
		"edge-0.json":               traceJSON("a"),
		"edge-2.json":               traceJSON("a", "c"),
		"end-s2.json":               traceJSON("a", "c", "✓"),
		"guard-0-0-leaf-true.json":  traceJSON("a"),
		"guard-1-0-leaf-false.json": traceJSON(),
		"guard-2-0-or.0-true.json":  traceJSON("a", "c"),
	}
	wantWarnings := []string{
		"warning: edge #1 (b) has no witness among the states explored",
		"warning: the guard item of edge #0 (a), conjunct 0, leaf false has no witness among the states explored",
		"warning: the guard item of edge #1 (b), conjunct 0, leaf true has no witness among the states explored",
		"warning: the guard item of edge #1 (b), conjunct 1, leaf true has no witness among the states explored",
		"warning: the guard item of edge #1 (b), conjunct 1, leaf false has no witness among the states explored",
		"warning: the guard item of edge #2 (c), conjunct 0, or.0 false has no witness among the states explored",
		"warning: the guard item of edge #2 (c), conjunct 0, or.1 true has no witness among the states explored",
		"warning: the guard item of edge #2 (c), conjunct 0, or.1 false has no witness among the states explored",
	}

	// Execute
	w, err := Search(t.Context(), g, 100, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := Write(dir, w, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}

	// Verify
	if diff := cmp.Diff(want, readFiles(t, dir)); diff != "" {
		t.Errorf("files (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(wantWarnings, w.Warnings(g.Edges(), 100)); diff != "" {
		t.Errorf("warnings (-want +got):\n%s", diff)
	}
}

func TestSearchGivesAWitnessOfAGuardItemAfterτTheEventThatFollows(t *testing.T) {
	// Setup: s0 -τ-> s1 -a-> s2, ending at s2, and s1 -b-> never taken,
	// each of a guard of one leaf, b's false.
	leaf := []guardtree.Tree{guardtree.Leaf()}
	g := &modeltest.Graph{
		Starts: []string{"s0"},
		Labels: []model.Edge{{Src: "s0", Channel: "tau", Guard: leaf}, {Src: "s1", Channel: "a", Guard: leaf}, {Src: "s1", Channel: "b", Guard: leaf}},
		Pairs:  map[string][]modeltest.Pair{"s0": {{Edge: 0, Next: "s1"}}, "s1": {{Edge: 1, Next: "s2"}}, "s2": {modeltest.End}},
		Guards: func(_ context.Context, _ model.State, edge int, _ []*value.Value) ([]guardtree.Conjunct, error) {
			return []guardtree.Conjunct{guardtree.EvaluatedOf(new(edge != 2))}, nil
		},
	}

	// Execute
	w, err := Search(t.Context(), g, 100, 1)

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range []GuardItem{{Edge: 0, Conjunct: 0, Leaf: "leaf", Value: true}, {Edge: 2, Conjunct: 0, Leaf: "leaf", Value: false}} {
		if got := w.Guards[item]; got == nil || !cmp.Equal(got.Events, []string{"a"}) {
			t.Errorf("the witness of %v = %v, want a", item, got)
		}
	}
}
