package tracechk_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
)

func TestNewMode(t *testing.T) {
	testCases := map[string]struct {
		Reading tracechk.Reading
		Expect  tracechk.Expect
		WantErr bool
	}{
		"must, member":           {Reading: tracechk.ReadingMust, Expect: tracechk.ExpectPresent},
		"may, member":            {Reading: tracechk.ReadingMay, Expect: tracechk.ExpectPresent},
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
	forked := "@startuml\nstate \"A\" as A\nstate \"B\" as B\nstate \"C\" as C\nstate \"D\" as D\n[*] --> A\nA --> B : p\nA --> C : p\nC --> D : q\n@enduml\n"
	guarded := "@startuml\nstate \"a\" as a\na : n ; n\nstate \"b\" as b\n[*] --> a : $n' = 0\na --> b : go ; $n = 0\n@enduml\n"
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
		"must, member: an accepted trace is no violation": {
			Reading: tracechk.ReadingMust, Expect: tracechk.ExpectPresent, Diagram: forked,
			Traces: []tracechk.Trace{trace([]string{"p"})},
		},
		"must, member: a rejected trace is one": {
			Reading: tracechk.ReadingMust, Expect: tracechk.ExpectPresent, Diagram: forked,
			Traces: []tracechk.Trace{trace([]string{"p"}), trace([]string{"p", "q"})}, Want: true,
		},
		"may, member: a trace no run performs is one": {
			Reading: tracechk.ReadingMay, Expect: tracechk.ExpectPresent, Diagram: forked,
			Traces: []tracechk.Trace{trace([]string{"q"})}, Want: true,
		},
		"may, member: a refusal the diagram cannot make is one": {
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
			d := read(t, tc.Diagram)
			m := newMode(t, tc.Reading, tc.Expect)
			results := tracechk.CheckAll(tracechk.MatchExact, m, d, tc.Traces)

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
