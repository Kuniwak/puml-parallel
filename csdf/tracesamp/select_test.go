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

// samples are the samples selector hands on while walk visits through it.
func samples(walk tracesamp.Walk, selector func(emit func([]string) bool) tracesamp.Visit) [][]string {
	got := [][]string{}
	walk(selector(func(trace []string) bool {
		got = append(got, trace)
		return true
	}))
	return got
}

func TestSelectEmitsATraceVisitedAgainOnce(t *testing.T) {
	// Setup
	s := tracesamp.New(step2test.MustRead(t, "test.puml", strings.NewReader(branching)))
	rng := rand.New(rand.NewPCG(1, 2))
	never := func(e string) float64 {
		if e == "y" {
			return 0
		}
		return 1
	}

	// Execute
	got := samples(s.RandomWalks(2, 3, rng, never), func(emit func([]string) bool) tracesamp.Visit {
		return s.Select(tracesamp.ByTrace, emit)
	})

	// Assert
	if diff := cmp.Diff([][]string{{"x", "x"}}, got); diff != "" {
		t.Error(diff)
	}
}

func TestSelectStopsWhenEmitSaysSo(t *testing.T) {
	// Setup
	s := tracesamp.New(step2test.MustRead(t, "test.puml", strings.NewReader(branching)))
	n := 0

	// Execute
	s.BFS(3)(s.Select(tracesamp.ByTrace, func([]string) bool { n++; return n < 2 }))

	// Assert
	if n != 2 {
		t.Errorf("want 2 samples, got %d", n)
	}
}

func TestSelectComplement(t *testing.T) {
	fields := "@startuml\nstate \"a\" as a\nstate \"b\" as b\n[*] --> a\na --> b : in?k\nnote as channels\n  channel in : K\nend note\n' CSDF-POST-MODE predicate\n@enduml\n"

	testCases := map[string]struct {
		Diagram  string
		Alphabet []string
		Want     [][]string
	}{
		"each entry no state of a trace's state set has an edge for, after the trace": {
			Diagram: forked, Alphabet: []string{"p", "q", "r"},
			Want: [][]string{{"q"}, {"r"}, {"p", "p"}, {"p", "r"}},
		},
		"an entry an edge matches, whatever its names, is no complement": {
			Diagram: fields, Alphabet: []string{"in", "in?x", "in!x", "in?x?y"},
			Want: [][]string{{"in"}, {"in!x"}, {"in?x?y"}, {"in?k", "in"}, {"in?k", "in?x"}, {"in?k", "in!x"}, {"in?k", "in?x?y"}},
		},
		"✓ is a complement where the state cannot terminate, and nothing follows ✓": {
			Diagram: "@startuml\nstate \"a\" as a\nstate \"b\" as b\n[*] --> a\na --> b : p\nb --> [*]\n' CSDF-POST-MODE predicate\n@enduml\n", Alphabet: []string{"p", "✓"},
			Want: [][]string{{"✓"}, {"p", "p"}},
		},
		"an event performed after a trace by an edge of its shape is no complement, whichever edge the trace was named after": {
			Diagram: shapes, Alphabet: []string{"c?z", "q"},
			Want: [][]string{{"q"}, {"c?x", "c?z"}},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			s := tracesamp.New(step2test.MustRead(t, "test.puml", strings.NewReader(tc.Diagram)))
			alphabet := make([]tracesamp.Entry, 0, len(tc.Alphabet))
			for _, text := range tc.Alphabet {
				e, err := tracesamp.ParseEntry(text)
				if err != nil {
					t.Fatal(err)
				}
				alphabet = append(alphabet, e)
			}

			// Execute
			got := samples(s.BFS(1), func(emit func([]string) bool) tracesamp.Visit {
				return s.SelectComplement(tracesamp.ByTrace, alphabet, emit)
			})

			// Assert
			if diff := cmp.Diff(tc.Want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestAlphabet(t *testing.T) {
	testCases := map[string]struct {
		Source string
		Want   []string
	}{
		"the visible events of the diagram, sorted, then ✓": {
			Source: "@startuml\nstate \"a\" as a\nstate \"b\" as b\n[*] --> a\na --> a : z\na --> a : tau\na --> a : in?k\na --> b : in?k\nnote as channels\n  channel in : K\nend note\n' CSDF-POST-MODE predicate\n@enduml\n",
			Want:   []string{"in?k", "z", "✓"},
		},
		"an event per shape, named after its first edge": {
			Source: "@startuml\nstate \"a\" as a\nstate \"b\" as b\n[*] --> a\na --> b : in?k\nb --> a : in?j\nnote as channels\n  channel in : K\nend note\n' CSDF-POST-MODE predicate\n@enduml\n",
			Want:   []string{"in?k", "✓"},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := step2test.MustRead(t, "test.puml", strings.NewReader(tc.Source))

			// Execute
			got := []string{}
			for _, e := range tracesamp.Alphabet(d) {
				got = append(got, e.Text)
			}

			// Assert
			if diff := cmp.Diff(tc.Want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestParseEntryRefusesWhatIsNoEvent(t *testing.T) {
	for _, text := range []string{"", "in?", "tau", "a b", "[*]", "✓?x"} {
		t.Run(text, func(t *testing.T) {
			// Execute
			_, err := tracesamp.ParseEntry(text)

			// Assert
			if err == nil {
				t.Errorf("want an error for %q", text)
			}
		})
	}
}

func TestParseEntryNamesTheSpellingOfTermination(t *testing.T) {
	// Execute
	_, err := tracesamp.ParseEntry("[*]")

	// Assert
	if err == nil || !strings.Contains(err.Error(), "termination is \"✓\"") {
		t.Errorf("want an error naming ✓ as termination, got %v", err)
	}
}

func TestSelect(t *testing.T) {
	// a goes to s1 by a, s1 to s2 by b, a straight to s2 by c, and s2 on to
	// s3 by d.
	shortcut := "@startuml\nstate \"s0\" as s0\nstate \"s1\" as s1\nstate \"s2\" as s2\nstate \"s3\" as s3\n[*] --> s0\ns0 --> s1 : a\ns1 --> s2 : b\ns0 --> s2 : c\ns2 --> s3 : d\n' CSDF-POST-MODE predicate\n@enduml\n"
	cycle := "@startuml\nstate \"a\" as a\nstate \"b\" as b\n[*] --> a\na --> b : x\nb --> a : y\n' CSDF-POST-MODE predicate\n@enduml\n"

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
			s := tracesamp.New(step2test.MustRead(t, "test.puml", strings.NewReader(tc.Diagram)))

			// Execute
			got := samples(exhaustive[tc.Strategy](s, tc.Depth), func(emit func([]string) bool) tracesamp.Visit {
				return s.Select(tc.Distinct, emit)
			})

			// Assert
			if diff := cmp.Diff(tc.Want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestSelectPanicsOnADistinctOfNoName(t *testing.T) {
	// Setup
	s := tracesamp.New(step2test.MustRead(t, "test.puml", strings.NewReader(branching)))
	defer func() {
		// Assert
		if recover() == nil {
			t.Error("want a panic")
		}
	}()

	// Execute
	s.Select(tracesamp.Distinct(99), func([]string) bool { return true })(tracesamp.Node{Trace: []string{}})
}

func TestAlphabetSourceGivenEntries(t *testing.T) {
	entries := []tracesamp.Entry{{Text: "a"}}
	testCases := map[string]struct {
		Source tracesamp.AlphabetSource
		Want   []tracesamp.Entry
		WantOK bool
	}{
		"FromDiagram": {Source: tracesamp.FromDiagram()},
		"Given":       {Source: tracesamp.Given(entries), Want: entries, WantOK: true},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, ok := tc.Source.GivenEntries()

			// Assert
			if ok != tc.WantOK || !slices.Equal(got, tc.Want) {
				t.Errorf("GivenEntries = %v, %v; want %v, %v", got, ok, tc.Want, tc.WantOK)
			}
		})
	}
}
