package refusals_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/refusals"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
	"github.com/google/go-cmp/cmp"
)

// diverge goes from A by x to B, which only diverges.
const diverge = "@startuml\nstate \"A\" as A\nstate \"B\" as B\n[*] --> A\nA --> B : x\nB --> B : tau\n' CSDF-POST-MODE predicate\n@enduml\n"

func TestFailuresPairTheTraceWithEachSetOrSayWhyNone(t *testing.T) {
	testCases := map[string]struct {
		Diagram  string
		Trace    []string
		Alphabet []string
		Kind     refusals.Kind
		Bound    refusals.Bound
		Want     []tracechk.Trace
		Reason   refusals.Reason
	}{
		"a maximal refusal a failure": {
			Diagram: choice, Trace: []string{}, Alphabet: []string{"a", "b"}, Kind: refusals.Maximal, Bound: refusals.Unbounded(),
			Want:   []tracechk.Trace{{Events: []string{}, Refusals: []tracechk.Refusal{{After: 0, Events: []string{"a"}}}}, {Events: []string{}, Refusals: []tracechk.Refusal{{After: 0, Events: []string{"b"}}}}},
			Reason: refusals.Complete,
		},
		"a minimal non-refusal a failure": {
			Diagram: choice, Trace: []string{}, Alphabet: []string{"a", "b"}, Kind: refusals.Complement, Bound: refusals.Unbounded(),
			Want:   []tracechk.Trace{{Events: []string{}, Refusals: []tracechk.Refusal{{After: 0, Events: []string{"a", "b"}}}}},
			Reason: refusals.Complete,
		},
		"at most count, cut short": {
			Diagram: choice, Trace: []string{}, Alphabet: []string{"a", "b"}, Kind: refusals.Maximal, Bound: refusals.AtMost(1),
			Want:   []tracechk.Trace{{Events: []string{}, Refusals: []tracechk.Refusal{{After: 0, Events: []string{"a"}}}}},
			Reason: refusals.Truncated,
		},
		"no stable state": {
			Diagram: diverge, Trace: []string{"x"}, Alphabet: []string{"x"}, Kind: refusals.Maximal, Bound: refusals.Unbounded(),
			Want: []tracechk.Trace{}, Reason: refusals.NoStableState,
		},
		"only the empty refusal": {
			Diagram: choice, Trace: []string{"a"}, Alphabet: []string{"c"}, Kind: refusals.Maximal, Bound: refusals.Unbounded(),
			Want: []tracechk.Trace{{Events: []string{"a"}, Refusals: []tracechk.Refusal{{After: 1, Events: []string{"c"}}}}}, Reason: refusals.Complete,
		},
		"every refusal a non-failure": {
			Diagram: diverge, Trace: []string{"x"}, Alphabet: []string{"x"}, Kind: refusals.Complement, Bound: refusals.Unbounded(),
			Want: []tracechk.Trace{}, Reason: refusals.EveryRefusalNonFailure,
		},
		"no non-failure": {
			Diagram: choice, Trace: []string{}, Alphabet: []string{"b"}, Kind: refusals.Complement, Bound: refusals.Unbounded(),
			Want: []tracechk.Trace{}, Reason: refusals.NoNonFailure,
		},
		"accepting the whole alphabet": {
			Diagram: diverge, Trace: []string{}, Alphabet: []string{"x"}, Kind: refusals.Maximal, Bound: refusals.Unbounded(),
			Want: []tracechk.Trace{}, Reason: refusals.OnlyEmptyRefusal,
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := step2test.MustRead(t, "test.puml", strings.NewReader(tc.Diagram))

			// Execute
			got, reason, err := refusals.Failures(d, tc.Trace, tc.Alphabet, tc.Kind, tc.Bound)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.Want, got); diff != "" {
				t.Error(diff)
			}
			if reason != tc.Reason {
				t.Errorf("want reason %d, got %d", tc.Reason, reason)
			}
		})
	}
}

func TestBoundShouldSayTheMostFailuresItGives(t *testing.T) {
	testCases := map[string]struct {
		Bound       refusals.Bound
		WantN       int
		WantBounded bool
	}{
		"at most n": {Bound: refusals.AtMost(3), WantN: 3, WantBounded: true},
		"at most 0": {Bound: refusals.AtMost(0), WantN: 0, WantBounded: true},
		"every one": {Bound: refusals.Unbounded(), WantN: 0, WantBounded: false},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			n, bounded := tc.Bound.Max()

			// Assert
			if n != tc.WantN || bounded != tc.WantBounded {
				t.Errorf("Max() = %d, %t, want %d, %t", n, bounded, tc.WantN, tc.WantBounded)
			}
		})
	}
}
