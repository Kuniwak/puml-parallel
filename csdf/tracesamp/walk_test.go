package tracesamp_test

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracesamp"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
	"github.com/google/go-cmp/cmp"
)

func read(t *testing.T, src string) *core.Diagram {
	t.Helper()
	d, err := step2test.Read(src)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// traces are the traces of the nodes visit is given, in order.
func traces(walk func(visit func(tracesamp.Node) tracesamp.Verdict)) [][]string {
	got := [][]string{}
	walk(func(n tracesamp.Node) tracesamp.Verdict {
		got = append(got, n.Trace)
		return tracesamp.Go
	})
	return got
}

// forked goes by tau to A, then p to B or to C, and only C goes on with q.
const forked = "@startuml\nstate \"I\" as I\nstate \"A\" as A\nstate \"B\" as B\nstate \"C\" as C\nstate \"D\" as D\n[*] --> I\nI --> A : tau\nA --> B : p\nA --> C : p\nC --> D : q\n@enduml\n"

// branching takes x or y forever.
const branching = "@startuml\nstate \"a\" as a\n[*] --> a\na --> a : x\na --> a : y\n@enduml\n"

func TestDFS(t *testing.T) {
	// Setup
	s := tracesamp.New(read(t, branching))

	// Execute
	got := traces(func(visit func(tracesamp.Node) tracesamp.Verdict) { s.DFS(2, visit) })

	// Assert
	want := [][]string{{}, {"x"}, {"x", "x"}, {"x", "y"}, {"y"}, {"y", "x"}, {"y", "y"}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Error(diff)
	}
}

func TestWalksStopWhenVisitSaysSo(t *testing.T) {
	s := tracesamp.New(read(t, branching))
	walks := map[string]func(int, func(tracesamp.Node) tracesamp.Verdict){"bfs": s.BFS, "dfs": s.DFS}
	for name, walk := range walks {
		t.Run(name, func(t *testing.T) {
			// Execute
			n := 0
			walk(3, func(tracesamp.Node) tracesamp.Verdict {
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

func TestWalksSkipTheTracesANodeSkippedBegins(t *testing.T) {
	s := tracesamp.New(read(t, branching))
	walks := map[string]func(int, func(tracesamp.Node) tracesamp.Verdict){"bfs": s.BFS, "dfs": s.DFS}
	for name, walk := range walks {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := [][]string{}
			walk(2, func(n tracesamp.Node) tracesamp.Verdict {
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

func TestWalk(t *testing.T) {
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
			s := tracesamp.New(read(t, tc.Diagram))
			rng := rand.New(rand.NewPCG(1, 2))

			// Execute
			got := s.Walk(3, rng, tc.Weight)

			// Assert
			if diff := cmp.Diff(tc.Want, got.Trace); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestBFS(t *testing.T) {
	testCases := map[string]struct {
		Diagram string
		Depth   int
		Want    [][]string
	}{
		"a linear diagram up to the depth": {
			Diagram: "@startuml\nstate \"a\" as a\nstate \"b\" as b\n[*] --> a\na --> b : x\nb --> a : y\n@enduml\n",
			Depth:   3,
			Want:    [][]string{{}, {"x"}, {"x", "y"}, {"x", "y", "x"}},
		},
		"two edges for one event from one state set make one trace, tau silent": {
			Diagram: forked,
			Depth:   5,
			Want:    [][]string{{}, {"p"}, {"p", "q"}},
		},
		"the events of a state set in sorted order, with their fields": {
			Diagram: "@startuml\nstate \"a\" as a\n[*] --> a\na --> a : z\na --> a : in?k\nnote as channels\n  channel in : K\nend note\n@enduml\n",
			Depth:   1,
			Want:    [][]string{{}, {"in?k"}, {"z"}},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			s := tracesamp.New(read(t, tc.Diagram))

			// Execute
			got := traces(func(visit func(tracesamp.Node) tracesamp.Verdict) { s.BFS(tc.Depth, visit) })

			// Assert
			if diff := cmp.Diff(tc.Want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}
