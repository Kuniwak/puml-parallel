package tracechk_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/google/go-cmp/cmp"
)

func TestRuns(t *testing.T) {
	forked := "@startuml\nstate \"A\" as A\nstate \"B\" as B\nstate \"C\" as C\nstate \"D\" as D\n[*] --> A\nA --> B : p\nA --> C : p\nC --> D : q\n@enduml\n"
	tauThenX := "@startuml\nstate \"a\" as a\nstate \"b\" as b\nstate \"c\" as c\n[*] --> a\na --> b : tau\nb --> c : x\nc --> a : tau\n@enduml\n"

	tauCycleAfter := "@startuml\nstate \"a\" as a\nstate \"b\" as b\nstate \"c\" as c\n[*] --> a\na --> b : x\nb --> c : tau\nc --> b : tau\n@enduml\n"
	insert := "@startuml\nstate \"a\" as a\nstate \"b\" as b\n[*] --> a\na --> b : insert?coin\nnote as channels\n  channel insert : coin\nend note\n@enduml\n"

	testCases := map[string]struct {
		Match   tracechk.Match
		Diagram string
		Trace   []string
		Want    func(es []core.Edge) []tracechk.Path
	}{
		"every path performing the whole trace is a run": {
			Diagram: forked, Trace: []string{"p"},
			Want: func(es []core.Edge) []tracechk.Path {
				return []tracechk.Path{{es[0]}, {es[1]}}
			},
		},
		"a run takes the tau edges before an event but none after the last": {
			Diagram: tauThenX, Trace: []string{"x"},
			Want: func(es []core.Edge) []tracechk.Path {
				return []tracechk.Path{{es[0], es[1]}}
			},
		},
		"the empty trace has the empty run": {
			Diagram: tauThenX, Trace: nil,
			Want: func(es []core.Edge) []tracechk.Path {
				return []tracechk.Path{nil}
			},
		},
		"a tau cycle after the last event is not followed": {
			Diagram: tauCycleAfter, Trace: []string{"x"},
			Want: func(es []core.Edge) []tracechk.Path {
				return []tracechk.Path{{es[0]}}
			},
		},
		"MatchPrefix looks up an event whose fields were stripped": {
			Match: tracechk.MatchPrefix, Diagram: insert, Trace: []string{"insert"},
			Want: func(es []core.Edge) []tracechk.Path {
				return []tracechk.Path{{es[0]}}
			},
		},
		"MatchExact does not": {
			Diagram: insert, Trace: []string{"insert"},
			Want: func(es []core.Edge) []tracechk.Path {
				return nil
			},
		},
		"a trace the diagram cannot perform has no run": {
			Diagram: forked, Trace: []string{"q"},
			Want: func(es []core.Edge) []tracechk.Path {
				return nil
			},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := read(t, tc.Diagram)
			m := tc.Match
			if m == nil {
				m = tracechk.MatchExact
			}

			// Execute
			got := tracechk.Runs(m, d, tc.Trace)

			// Assert
			if diff := cmp.Diff(tc.Want(d.Edges), got); diff != "" {
				t.Error(diff)
			}
		})
	}
}
