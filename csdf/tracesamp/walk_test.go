package tracesamp_test

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/tracesamp"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
	"github.com/google/go-cmp/cmp"
)

// traces are the traces of the nodes walk visits, in order.
func traces(walk tracesamp.Walk) [][]string {
	got := [][]string{}
	walk(func(n tracesamp.Node) tracesamp.Verdict {
		got = append(got, n.Trace)
		return tracesamp.Go
	})
	return got
}

// forked goes by tau to A, then p to B or to C, and only C goes on with q.
const forked = "@startuml\nstate \"I\" as I\nstate \"A\" as A\nstate \"B\" as B\nstate \"C\" as C\nstate \"D\" as D\n[*] --> I\nI --> A : tau\nA --> B : p\nA --> C : p\nC --> D : q\n' CSDF-POST-MODE predicate\n@enduml\n"

// shapes goes from I by c?x to A or by c?y to B, two edges of one shape, and
// only B goes on with q.
const shapes = "@startuml\nstate \"I\" as I\nstate \"A\" as A\nstate \"B\" as B\nstate \"C\" as C\n[*] --> I\nI --> A : c?x\nI --> B : c?y\nB --> C : q\nnote as channels\n  channel c : T\nend note\n' CSDF-POST-MODE predicate\n@enduml\n"

// branching takes x or y forever.
const branching = "@startuml\nstate \"a\" as a\n[*] --> a\na --> a : x\na --> a : y\n' CSDF-POST-MODE predicate\n@enduml\n"

// exhaustive are the walks visiting every trace up to a depth.
var exhaustive = map[string]func(s *tracesamp.Sampler, depth int) tracesamp.Walk{
	"bfs": (*tracesamp.Sampler).BFS,
	"dfs": (*tracesamp.Sampler).DFS,
}

func TestExhaustiveWalks(t *testing.T) {
	testCases := map[string]struct {
		Walk    string
		Diagram string
		Depth   int
		Want    [][]string
	}{
		"bfs: a linear diagram up to the depth": {
			Walk:    "bfs",
			Diagram: "@startuml\nstate \"a\" as a\nstate \"b\" as b\n[*] --> a\na --> b : x\nb --> a : y\n' CSDF-POST-MODE predicate\n@enduml\n",
			Depth:   3,
			Want:    [][]string{{}, {"x"}, {"x", "y"}, {"x", "y", "x"}},
		},
		"bfs: two edges for one event from one state set make one trace, tau silent": {
			Walk: "bfs", Diagram: forked, Depth: 5,
			Want: [][]string{{}, {"p"}, {"p", "q"}},
		},
		"bfs: the events of a state set in sorted order, with their fields": {
			Walk:    "bfs",
			Diagram: "@startuml\nstate \"a\" as a\n[*] --> a\na --> a : z\na --> a : in?k\nnote as channels\n  channel in : K\nend note\n' CSDF-POST-MODE predicate\n@enduml\n",
			Depth:   1,
			Want:    [][]string{{}, {"in?k"}, {"z"}},
		},
		"bfs: edges of one shape make one trace, spelled after the first edge": {
			Walk: "bfs", Diagram: shapes, Depth: 3,
			Want: [][]string{{}, {"c?x"}, {"c?x", "q"}},
		},
		"bfs: shorter traces first": {
			Walk: "bfs", Diagram: branching, Depth: 2,
			Want: [][]string{{}, {"x"}, {"y"}, {"x", "x"}, {"x", "y"}, {"y", "x"}, {"y", "y"}},
		},
		"dfs: a trace before the traces it begins": {
			Walk: "dfs", Diagram: branching, Depth: 2,
			Want: [][]string{{}, {"x"}, {"x", "x"}, {"x", "y"}, {"y"}, {"y", "x"}, {"y", "y"}},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			s := tracesamp.New(step2test.MustRead(t, "test.puml", strings.NewReader(tc.Diagram)))

			// Execute
			got := traces(exhaustive[tc.Walk](s, tc.Depth))

			// Assert
			if diff := cmp.Diff(tc.Want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestExhaustiveWalksStopWhenVisitSaysSo(t *testing.T) {
	for name, walk := range exhaustive {
		t.Run(name, func(t *testing.T) {
			// Setup
			s := tracesamp.New(step2test.MustRead(t, "test.puml", strings.NewReader(branching)))
			n := 0

			// Execute
			walk(s, 3)(func(tracesamp.Node) tracesamp.Verdict {
				n++
				if n < 3 {
					return tracesamp.Go
				}
				return tracesamp.Stop
			})

			// Assert
			if n != 3 {
				t.Errorf("want 3 visits, got %d", n)
			}
		})
	}
}

func TestExhaustiveWalksSkipTheTracesANodeSkippedBegins(t *testing.T) {
	for name, walk := range exhaustive {
		t.Run(name, func(t *testing.T) {
			// Setup
			s := tracesamp.New(step2test.MustRead(t, "test.puml", strings.NewReader(branching)))
			got := [][]string{}

			// Execute
			walk(s, 2)(func(n tracesamp.Node) tracesamp.Verdict {
				got = append(got, n.Trace)
				if len(n.Trace) == 1 && n.Trace[0] == "x" {
					return tracesamp.Skip
				}
				return tracesamp.Go
			})

			// Assert
			if len(got) != 5 || slices.ContainsFunc(got, func(tr []string) bool { return len(tr) == 2 && tr[0] == "x" }) {
				t.Errorf("want the traces beginning with x skipped, got %v", got)
			}
		})
	}
}

func TestRandomWalk(t *testing.T) {
	testCases := map[string]struct {
		Diagram string
		Weight  func(string) float64
		Want    []string
	}{
		"an event of weight 0 is never taken": {
			Diagram: branching,
			Weight: func(e string) float64 {
				if e == "y" {
					return 0
				}
				return 1
			},
			Want: []string{"x", "x", "x"},
		},
		"a walk ends where no event is enabled": {
			Diagram: forked,
			Weight:  func(string) float64 { return 1 },
			Want:    []string{"p", "q"},
		},
		"a walk ends where every enabled event weighs 0": {
			Diagram: branching,
			Weight:  func(string) float64 { return 0 },
			Want:    []string{},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			s := tracesamp.New(step2test.MustRead(t, "test.puml", strings.NewReader(tc.Diagram)))
			rng := rand.New(rand.NewPCG(1, 2))

			// Execute
			got := s.RandomWalk(3, rng, tc.Weight)

			// Assert
			if diff := cmp.Diff(tc.Want, got.Trace); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestRandomWalksVisitTheEndOfEachOfCountWalks(t *testing.T) {
	// Setup
	s := tracesamp.New(step2test.MustRead(t, "test.puml", strings.NewReader(forked)))
	rng := rand.New(rand.NewPCG(1, 2))

	// Execute
	got := traces(s.RandomWalks(3, 2, rng, func(string) float64 { return 1 }))

	// Assert
	if diff := cmp.Diff([][]string{{"p", "q"}, {"p", "q"}}, got); diff != "" {
		t.Error(diff)
	}
}

func TestWalkOfIsTheWalkTheStrategyNames(t *testing.T) {
	testCases := map[string]struct {
		Strategy tracesamp.Strategy
		Want     func(s *tracesamp.Sampler) tracesamp.Walk
	}{
		"bfs": {Strategy: tracesamp.StrategyBFS, Want: func(s *tracesamp.Sampler) tracesamp.Walk { return s.BFS(2) }},
		"dfs": {Strategy: tracesamp.StrategyDFS, Want: func(s *tracesamp.Sampler) tracesamp.Walk { return s.DFS(2) }},
		"random, drawing from the seed": {Strategy: tracesamp.StrategyRandom, Want: func(s *tracesamp.Sampler) tracesamp.Walk {
			return s.RandomWalks(2, 3, rand.New(rand.NewPCG(7, 0)), func(string) float64 { return 1 })
		}},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			s := tracesamp.New(step2test.MustRead(t, "test.puml", strings.NewReader(branching)))

			// Execute
			walk, err := s.WalkOf(tc.Strategy, 2, tracesamp.RandomParams{Count: 3, Seed: 7, Weights: map[string]float64{}})

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(traces(tc.Want(s)), traces(walk)); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestWalkOfRefusesAWeightOfAChannelNoEdgeIsOn(t *testing.T) {
	// Setup
	s := tracesamp.New(step2test.MustRead(t, "test.puml", strings.NewReader(branching)))

	// Execute
	_, err := s.WalkOf(tracesamp.StrategyRandom, 2, tracesamp.RandomParams{Count: 3, Seed: 7, Weights: map[string]float64{"nowhere": 1}})

	// Assert
	if err == nil {
		t.Error("want an error")
	}
}

func TestBounded(t *testing.T) {
	testCases := map[string]struct {
		Count    int
		EmitSays bool
		Want     []bool
	}{
		"stops after count samples": {Count: 2, EmitSays: true, Want: []bool{true, false}},
		"never stops with no bound": {Count: 0, EmitSays: true, Want: []bool{true, true, true}},
		"stops when emit does":      {Count: 0, EmitSays: false, Want: []bool{false}},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			emitted := 0
			bounded := tracesamp.Bounded(tc.Count, func([]string) bool { emitted++; return tc.EmitSays })

			// Execute
			got := []bool{}
			for range tc.Want {
				got = append(got, bounded([]string{"x"}))
			}

			// Assert
			if diff := cmp.Diff(tc.Want, got); diff != "" {
				t.Error(diff)
			}
			if emitted != len(tc.Want) {
				t.Errorf("emitted %d samples, want %d", emitted, len(tc.Want))
			}
		})
	}
}

func TestWalkOfPanicsOnAStrategyOfNoName(t *testing.T) {
	// Setup
	s := tracesamp.New(step2test.MustRead(t, "test.puml", strings.NewReader(branching)))
	defer func() {
		// Assert
		if recover() == nil {
			t.Error("want a panic")
		}
	}()

	// Execute
	_, _ = s.WalkOf("bogus", 2, tracesamp.RandomParams{})
}
