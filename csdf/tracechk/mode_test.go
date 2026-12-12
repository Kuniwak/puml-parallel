package tracechk_test

import (
	"io"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
)

func TestNewMode(t *testing.T) {
	testCases := map[string]struct {
		Reading tracechk.Reading
		Expect  tracechk.Expect
		WantErr bool
	}{
		"must, present":          {Reading: tracechk.ReadingMust, Expect: tracechk.ExpectPresent},
		"may, present":           {Reading: tracechk.ReadingMay, Expect: tracechk.ExpectPresent},
		"may, absent":            {Reading: tracechk.ReadingMay, Expect: tracechk.ExpectAbsent},
		"must, absent":           {Reading: tracechk.ReadingMust, Expect: tracechk.ExpectAbsent, WantErr: true},
		"no reading":             {Reading: tracechk.Reading(0), Expect: tracechk.ExpectPresent, WantErr: true},
		"an unknown reading":     {Reading: tracechk.Reading(99), Expect: tracechk.ExpectPresent, WantErr: true},
		"an unknown expectation": {Reading: tracechk.ReadingMay, Expect: tracechk.Expect(99), WantErr: true},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			m, err := tracechk.NewMode(tc.Reading, tc.Expect)

			// Assert
			if tc.WantErr {
				if err == nil {
					t.Errorf("want an error, got %#v", m)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if m.Reading() != tc.Reading || m.Expect() != tc.Expect {
				t.Errorf("got %#v", m)
			}
		})
	}
}

func TestModeViolated(t *testing.T) {
	forked := "@startuml\nstate \"A\" as A\nstate \"B\" as B\nstate \"C\" as C\nstate \"D\" as D\n[*] --> A\nA --> B : p\nA --> C : p\nC --> D : q\n' CSDF-POST-MODE predicate\n@enduml\n"
	guardedFork := "@startuml\nstate \"A\" as A\nA : n ; n\nstate \"B\" as B\nstate \"C\" as C\nstate \"D\" as D\n[*] --> A : $n' = 0\nA --> B : p ; $n = 0\nA --> C : p\nC --> D : q\n' CSDF-POST-MODE predicate\n@enduml\n"
	guarded := "@startuml\nstate \"a\" as a\na : n ; n\nstate \"b\" as b\n[*] --> a : $n' = 0\na --> b : go ; $n = 0\n' CSDF-POST-MODE predicate\n@enduml\n"
	trace := func(events []string, refusals ...tracechk.Refusal) tracechk.Trace {
		return tracechk.Trace{Events: events, Refusals: refusals}
	}
	testCases := map[string]struct {
		Reading tracechk.Reading
		Expect  tracechk.Expect
		Diagram string
		Traces  []tracechk.Trace
		Want    bool
	}{
		"must, present: an accepted trace is no violation": {
			Reading: tracechk.ReadingMust, Expect: tracechk.ExpectPresent, Diagram: forked,
			Traces: []tracechk.Trace{trace([]string{"p"})},
		},
		"must, present: a state refusing the next event along a path with no clause is one": {
			Reading: tracechk.ReadingMust, Expect: tracechk.ExpectPresent, Diagram: forked,
			Traces: []tracechk.Trace{trace([]string{"p"}), trace([]string{"p", "q"})}, Want: true,
		},
		"must, present: a state refusing the next event only if the clauses along its path hold is no violation": {
			Reading: tracechk.ReadingMust, Expect: tracechk.ExpectPresent, Diagram: guardedFork,
			Traces: []tracechk.Trace{trace([]string{"p", "q"})},
		},
		"must, present: a trace no run performs is one": {
			Reading: tracechk.ReadingMust, Expect: tracechk.ExpectPresent, Diagram: forked,
			Traces: []tracechk.Trace{trace([]string{"q"})}, Want: true,
		},
		"may, present: a trace no run performs is one": {
			Reading: tracechk.ReadingMay, Expect: tracechk.ExpectPresent, Diagram: forked,
			Traces: []tracechk.Trace{trace([]string{"q"})}, Want: true,
		},
		"may, present: a refusal the diagram cannot make is one": {
			Reading: tracechk.ReadingMay, Expect: tracechk.ExpectPresent, Diagram: forked,
			Traces: []tracechk.Trace{trace(nil, tracechk.Refusal{After: 0, Events: []string{"p"}})}, Want: true,
		},
		"may, absent: a trace present whatever the clauses is one": {
			Reading: tracechk.ReadingMay, Expect: tracechk.ExpectAbsent, Diagram: forked,
			Traces: []tracechk.Trace{trace([]string{"q"}), trace([]string{"p", "q"}, tracechk.Refusal{After: 2, Events: []string{"p"}})}, Want: true,
		},
		"may, absent: a trace present only if its clauses hold is no violation": {
			Reading: tracechk.ReadingMay, Expect: tracechk.ExpectAbsent, Diagram: guarded,
			Traces: []tracechk.Trace{trace([]string{"go"})},
		},
		"may, absent: a trace no run performs is no violation": {
			Reading: tracechk.ReadingMay, Expect: tracechk.ExpectAbsent, Diagram: forked,
			Traces: []tracechk.Trace{trace([]string{"q"})},
		},
		"may, absent: a refusal the diagram cannot make is no violation": {
			Reading: tracechk.ReadingMay, Expect: tracechk.ExpectAbsent, Diagram: forked,
			Traces: []tracechk.Trace{trace(nil, tracechk.Refusal{After: 0, Events: []string{"p"}})},
		},
		"may, absent: a refusal not shown is no violation": {
			Reading: tracechk.ReadingMay, Expect: tracechk.ExpectAbsent, Diagram: guarded,
			Traces: []tracechk.Trace{trace(nil, tracechk.Refusal{After: 0, Events: []string{"go"}})},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := step2test.MustRead(t, "test.puml", strings.NewReader(tc.Diagram))
			m := tracechk.MustNewMode(tc.Reading, tc.Expect)
			results := tracechk.CheckAll(m, d, tc.Traces)

			// Execute
			got, err := m.Violated(d, results)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.Want {
				t.Errorf("Violated = %v, want %v", got, tc.Want)
			}
		})
	}
}

func TestTheZeroModePanics(t *testing.T) {
	// Assert
	defer func() {
		if recover() == nil {
			t.Error("want a panic")
		}
	}()

	// Execute
	tracechk.Mode{}.Reading()
}

func TestTheMustReadingIsTheTraceWithNoFailureOfTheNextEvent(t *testing.T) {
	// The must reading of π = a_1 … a_n requires π ∈ traces ∧ ∀ i < n.
	// (a_1 … a_i, {a_(i+1)}) ∉ failures: it is violated iff the may reading
	// of π is, or some failure (a_1 … a_i, {a_(i+1)}) is present for certain.
	diagrams := map[string]string{
		"a fork refusing q with no clause":  "@startuml\nstate \"A\" as A\nstate \"B\" as B\nstate \"C\" as C\nstate \"D\" as D\n[*] --> A\nA --> B : p\nA --> C : p\nC --> D : q\n' CSDF-POST-MODE predicate\n@enduml\n",
		"a fork refusing q under a guard":   "@startuml\nstate \"A\" as A\nA : n ; n\nstate \"B\" as B\nstate \"C\" as C\nstate \"D\" as D\n[*] --> A : $n' = 0\nA --> B : p ; $n = 0\nA --> C : p\nC --> D : q\n' CSDF-POST-MODE predicate\n@enduml\n",
		"a state left by a guarded tau":     "@startuml\nstate \"a\" as a\na : n ; n\nstate \"b\" as b\nstate \"c\" as c\n[*] --> a : $n' = 0\na --> b : tau ; $n = 0\nb --> c : q\na --> c : p\nc --> a : q\n' CSDF-POST-MODE predicate\n@enduml\n",
		"a line refusing nothing it offers": "@startuml\nstate \"a\" as a\nstate \"b\" as b\n[*] --> a\na --> b : p\nb --> a : q\n' CSDF-POST-MODE predicate\n@enduml\n",
	}
	traces := [][]string{{"p"}, {"p", "q"}, {"q"}, {"p", "q", "p"}, {"q", "p"}}
	run := func(t *testing.T, mode tracechk.Mode, d *core.Diagram, tr tracechk.Trace) bool {
		t.Helper()
		violated, err := tracechk.Run(mode, d, []tracechk.Trace{tr}, io.Discard, core.AsWritten)
		if err != nil {
			t.Fatal(err)
		}
		return violated
	}
	for name, src := range diagrams {
		for _, events := range traces {
			t.Run(name+"/"+strings.Join(events, " "), func(t *testing.T) {
				// Setup
				d := step2test.MustRead(t, "test.puml", strings.NewReader(src))
				want := run(t, tracechk.MustNewMode(tracechk.ReadingMay, tracechk.ExpectPresent), d, tracechk.Trace{Events: events})
				for i := range events {
					failure := tracechk.Trace{Events: events[:i], Refusals: []tracechk.Refusal{{After: i, Events: events[i : i+1]}}}
					want = want || run(t, tracechk.MustNewMode(tracechk.ReadingMay, tracechk.ExpectAbsent), d, failure)
				}

				// Execute
				got := run(t, tracechk.MustNewMode(tracechk.ReadingMust, tracechk.ExpectPresent), d, tracechk.Trace{Events: events})

				// Assert
				if got != want {
					t.Errorf("violated under the must reading = %v, want %v", got, want)
				}
			})
		}
	}
}

func TestMustNewMode(t *testing.T) {
	testCases := map[string]struct {
		Reading   tracechk.Reading
		Expect    tracechk.Expect
		WantPanic bool
	}{
		"may, absent":  {Reading: tracechk.ReadingMay, Expect: tracechk.ExpectAbsent},
		"must, absent": {Reading: tracechk.ReadingMust, Expect: tracechk.ExpectAbsent, WantPanic: true},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			want, wantErr := tracechk.NewMode(tc.Reading, tc.Expect)

			// Execute
			got, panicked := func() (m tracechk.Mode, panicked bool) {
				defer func() { panicked = recover() != nil }()
				return tracechk.MustNewMode(tc.Reading, tc.Expect), false
			}()

			// Assert
			if panicked != tc.WantPanic || panicked != (wantErr != nil) {
				t.Fatalf("want a panic %v as NewMode's error %v, got %v", tc.WantPanic, wantErr, panicked)
			}
			if got != want {
				t.Errorf("want NewMode's mode %#v, got %#v", want, got)
			}
		})
	}
}
