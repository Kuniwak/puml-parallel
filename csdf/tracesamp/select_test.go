package tracesamp_test

import (
	"math/rand/v2"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/tracesamp"
	"github.com/google/go-cmp/cmp"
)

// samples are the samples emitted while walk visits through visit.
func samples(walk func(func(tracesamp.Node) tracesamp.Verdict), selector func(emit func([]string) bool) func(tracesamp.Node) tracesamp.Verdict) [][]string {
	got := [][]string{}
	walk(selector(func(trace []string) bool {
		got = append(got, trace)
		return true
	}))
	return got
}

func TestSelectEmitsATraceVisitedAgainOnce(t *testing.T) {
	// Setup
	s := tracesamp.New(read(t, branching))
	rng := rand.New(rand.NewPCG(1, 2))
	never := func(e string) float64 {
		if e == "y" {
			return 0
		}
		return 1
	}

	// Execute
	got := samples(func(v func(tracesamp.Node) tracesamp.Verdict) {
		for range 3 {
			v(s.Walk(2, rng, never))
		}
	}, func(emit func([]string) bool) func(tracesamp.Node) tracesamp.Verdict {
		return s.Select(tracesamp.ByTrace, emit)
	})

	// Assert
	if diff := cmp.Diff([][]string{{"x", "x"}}, got); diff != "" {
		t.Error(diff)
	}
}

func TestSelectStopsWhenEmitSaysSo(t *testing.T) {
	// Setup
	s := tracesamp.New(read(t, branching))
	n := 0

	// Execute
	s.BFS(3, s.Select(tracesamp.ByTrace, func([]string) bool { n++; return n < 2 }))

	// Assert
	if n != 2 {
		t.Errorf("want 2 samples, got %d", n)
	}
}

func TestSelect(t *testing.T) {
	// a goes to s1 by a, s1 to s2 by b, a straight to s2 by c, and s2 on to
	// s3 by d.
	shortcut := "@startuml\nstate \"s0\" as s0\nstate \"s1\" as s1\nstate \"s2\" as s2\nstate \"s3\" as s3\n[*] --> s0\ns0 --> s1 : a\ns1 --> s2 : b\ns0 --> s2 : c\ns2 --> s3 : d\n@enduml\n"
	cycle := "@startuml\nstate \"a\" as a\nstate \"b\" as b\n[*] --> a\na --> b : x\nb --> a : y\n@enduml\n"

	testCases := map[string]struct {
		Diagram  string
		Strategy string
		Depth    int
		Distinct tracesamp.Distinct
		Want     [][]string
	}{
		"every trace by trace": {
			Diagram: cycle, Strategy: "bfs", Depth: 2, Distinct: tracesamp.ByTrace,
			Want: [][]string{{}, {"x"}, {"x", "y"}},
		},
		"the first trace of each state set by state set": {
			Diagram: cycle, Strategy: "bfs", Depth: 5, Distinct: tracesamp.ByStateSet,
			Want: [][]string{{}, {"x"}},
		},
		"a state set found deep first is gone on from where it is found shallower": {
			Diagram: shortcut, Strategy: "dfs", Depth: 2, Distinct: tracesamp.ByStateSet,
			Want: [][]string{{}, {"a"}, {"a", "b"}, {"c", "d"}},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			s := tracesamp.New(read(t, tc.Diagram))
			walk := map[string]func(int, func(tracesamp.Node) tracesamp.Verdict){"bfs": s.BFS, "dfs": s.DFS}[tc.Strategy]

			// Execute
			got := samples(func(v func(tracesamp.Node) tracesamp.Verdict) { walk(tc.Depth, v) }, func(emit func([]string) bool) func(tracesamp.Node) tracesamp.Verdict {
				return s.Select(tc.Distinct, emit)
			})

			// Assert
			if diff := cmp.Diff(tc.Want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}
