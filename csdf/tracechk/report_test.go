package tracechk_test

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
	"github.com/google/go-cmp/cmp"
)

var update = flag.Bool("update", false, "rewrite the expected reports")

// TestWriteMarkdown holds the report of each trace to the expected one in
// testdata, which names the values at each step of a path apart: v@i is the
// variable v after step i, and k#i the field k step i receives.
func TestWriteMarkdown(t *testing.T) {
	testCases := map[string]struct {
		Diagram  string
		Reading  tracechk.Reading
		Expect   tracechk.Expect
		Trace    []string
		Refusals []tracechk.Refusal
		Golden   string
	}{
		"a refusing branch says where and along which path": {
			Reading: tracechk.ReadingMust,
			Diagram: `@startuml
state "A" as A
A : n ; n
state "B" as B
state "C" as C
state "D" as D
[*] --> A : $n' = 0
A --> B : p ; $n = 0
A --> C : p
C --> D : q
' CSDF-POST-MODE predicate
@enduml
`,
			Trace:  []string{"p", "q"},
			Golden: "refusing.md",
		},
		"a run ending in ✓ names the end edge it takes, and no state after it": {
			Reading: tracechk.ReadingMay,
			Diagram: `@startuml
state "a" as a
a : n ; n
state "b" as b
b : n ; n
[*] --> a : $n' = 0
a --> b : x ; ; $n' = $n + 1
b --> [*]
' CSDF-POST-MODE predicate
@enduml
`,
			Trace:  []string{"x", "✓"},
			Golden: "terminated.md",
		},
		"a state with an end edge, never refusing ✓, adds no clause to the obligation of its path": {
			Reading: tracechk.ReadingMust,
			Diagram: "@startuml\nstate \"a\" as a\na : n ; n\nstate \"b\" as b\nb : n ; n\n[*] --> a : $n' = 0\na --> b : x ; ; $n' = $n + 1\nb --> [*]\n' CSDF-POST-MODE predicate\n@enduml\n",
			Trace:   []string{"x", "✓"},
			Golden:  "terminatedmust.md",
		},
		"a refusing branch along a path with no clause fails the requirement whatever the clauses": {
			Reading: tracechk.ReadingMust,
			Diagram: "@startuml\nstate \"A\" as A\nstate \"B\" as B\nstate \"C\" as C\nstate \"D\" as D\n[*] --> A\nA --> B : p\nA --> C : p\nC --> D : q\n' CSDF-POST-MODE predicate\n@enduml\n",
			Trace:   []string{"p", "q"},
			Golden:  "requirementfails.md",
		},
		"an accepted trace states one obligation per prefix path, each received field bound per step": {
			Reading: tracechk.ReadingMust,
			Diagram: `@startuml
state "a" as a
a : n ; n
state "b" as b
b : n ; n
b : m ; m
[*] --> a : $n' = 0
a --> b : x?k ; $n < $k ; $n' = $n + $k ∧ $m' = 0
b --> a : tau ; $m = 0 ; $n' = $n
b --> b : y ; $m > 0 ; $n' = $n ∧ $m' = $m
a --> a : y ; $n > 0 ; $n' = $n
note as channels
  channel x : k
end note
' CSDF-POST-MODE predicate
@enduml
`,
			Trace:  []string{"x?k", "y"},
			Golden: "received.md",
		},
		"a refusal no stable state makes says where and which states have an edge for it": {
			Reading: tracechk.ReadingMust,
			Diagram: `@startuml
state "A" as A
state "B" as B
[*] --> A
A --> B : p
B --> A : q
' CSDF-POST-MODE predicate
@enduml
`,
			Trace:    []string{"p"},
			Refusals: []tracechk.Refusal{{After: 1, Events: []string{"q"}}},
			Golden:   "unrefused.md",
		},
		"a refusal no state makes because each diverges says so": {
			Reading:  tracechk.ReadingMust,
			Diagram:  "@startuml\nstate \"A\" as A\n[*] --> A\nA --> A : tau\n' CSDF-POST-MODE predicate\n@enduml\n",
			Refusals: []tracechk.Refusal{{After: 0, Events: []string{"x"}}},
			Golden:   "diverging.md",
		},
		"a refusal only guarded edges block is not shown, with the edges that would have to be disabled": {
			Reading: tracechk.ReadingMust,
			Diagram: `@startuml
state "A" as A
A : n ; n
state "B" as B
[*] --> A : $n' = 0
A --> B : q ; $n = 0
' CSDF-POST-MODE predicate
@enduml
`,
			Refusals: []tracechk.Refusal{{After: 0, Events: []string{"q"}}},
			Golden:   "notshown.md",
		},
		"an accepted refusal states that some path to a refusing state is feasible": {
			Reading: tracechk.ReadingMust,
			Diagram: `@startuml
state "A" as A
A : n ; n
state "B" as B
B : n ; n
state "C" as C
C : n ; n
[*] --> A : $n' = 0
A --> B : p ; $n = 0 ; $n' = $n
A --> C : p ; ; $n' = $n
C --> A : q ; ; $n' = $n
' CSDF-POST-MODE predicate
@enduml
`,
			Trace:    []string{"p"},
			Refusals: []tracechk.Refusal{{After: 1, Events: []string{"q"}}},
			Golden:   "refused.md",
		},
		"under the may reading, an event no state has an edge for rejects the trace whatever the clauses": {
			Diagram: `@startuml
state "A" as A
A : n ; n
state "B" as B
state "C" as C
state "D" as D
[*] --> A : $n' = 0
A --> B : p ; $n = 0
A --> C : p
C --> D : q
' CSDF-POST-MODE predicate
@enduml
`,
			Reading: tracechk.ReadingMay,
			Trace:   []string{"p", "r"},
			Golden:  "mayrejected.md",
		},
		"under the may reading, an accepted trace states that some run is feasible, and each refusal that some path to it is": {
			Diagram: `@startuml
state "A" as A
A : n ; n
state "B" as B
B : n ; n
state "C" as C
C : n ; n
state "D" as D
[*] --> A : $n' = 0
A --> B : p ; $n = 0 ; $n' = $n
A --> C : p ; $n > 0 ; $n' = $n
A --> D : p
C --> A : q ; ; $n' = $n
D --> A : q ; ; $n' = 1
' CSDF-POST-MODE predicate
@enduml
`,
			Reading:  tracechk.ReadingMay,
			Trace:    []string{"p", "q"},
			Refusals: []tracechk.Refusal{{After: 1, Events: []string{"q"}}},
			Golden:   "mayaccepted.md",
		},
		"expecting absence, a trace no run performs is absent": {
			Diagram: `@startuml
state "A" as A
A : n ; n
state "B" as B
state "C" as C
state "D" as D
[*] --> A : $n' = 0
A --> B : p ; $n = 0
A --> C : p
C --> D : q
' CSDF-POST-MODE predicate
@enduml
`,
			Reading: tracechk.ReadingMay,
			Expect:  tracechk.ExpectAbsent,
			Trace:   []string{"p", "r"},
			Golden:  "absentrejected.md",
		},
		"expecting absence, a refusal the diagram cannot make is absent": {
			Diagram:  "@startuml\nstate \"A\" as A\nstate \"B\" as B\n[*] --> A\nA --> B : p\nB --> A : q\n' CSDF-POST-MODE predicate\n@enduml\n",
			Reading:  tracechk.ReadingMay,
			Expect:   tracechk.ExpectAbsent,
			Trace:    []string{"p"},
			Refusals: []tracechk.Refusal{{After: 1, Events: []string{"q"}}},
			Golden:   "absentunrefused.md",
		},
		"expecting absence, a present trace states when it would be absent": {
			Diagram: `@startuml
state "A" as A
A : n ; n
state "B" as B
B : n ; n
state "C" as C
C : n ; n
state "D" as D
[*] --> A : $n' = 0
A --> B : p ; $n = 0 ; $n' = $n
A --> C : p ; $n > 0 ; $n' = $n
A --> D : p
C --> A : q ; ; $n' = $n
D --> A : q ; ; $n' = 1
' CSDF-POST-MODE predicate
@enduml
`,
			Reading:  tracechk.ReadingMay,
			Expect:   tracechk.ExpectAbsent,
			Trace:    []string{"p", "q"},
			Refusals: []tracechk.Refusal{{After: 1, Events: []string{"q"}}},
			Golden:   "absentpresent.md",
		},
		"expecting absence, a refusal a guarded edge blocks counts toward presence": {
			Diagram: `@startuml
state "A" as A
A : n ; n
state "B" as B
B : n ; n
state "E" as E
E : n ; n
state "F" as F
[*] --> A : $n' = 0
A --> B : p ; $n = 1 ; $n' = $n
A --> E : p ; ; $n' = $n
E --> F : q ; $n > 5
' CSDF-POST-MODE predicate
@enduml
`,
			Reading:  tracechk.ReadingMay,
			Expect:   tracechk.ExpectAbsent,
			Trace:    []string{"p"},
			Refusals: []tracechk.Refusal{{After: 1, Events: []string{"q"}}},
			Golden:   "absentguarded.md",
		},
		"expecting absence, a refusal not shown states what makes it absent": {
			Diagram: `@startuml
state "A" as A
A : n ; n
state "B" as B
[*] --> A : $n' = 0
A --> B : q ; $n = 0
' CSDF-POST-MODE predicate
@enduml
`,
			Reading:  tracechk.ReadingMay,
			Expect:   tracechk.ExpectAbsent,
			Refusals: []tracechk.Refusal{{After: 0, Events: []string{"q"}}},
			Golden:   "absentnotshown.md",
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := step2test.MustRead(t, "test.puml", strings.NewReader(tc.Diagram))
			golden := filepath.Join("testdata", tc.Golden)
			var sb strings.Builder

			// Execute
			err := tracechk.WriteMarkdown(&sb, d, tracechk.Check(tc.Reading, d, tracechk.Trace{Name: "trace.json", Events: tc.Trace, Refusals: tc.Refusals}), tracechk.MustNewMode(tc.Reading, tc.Expect), core.AsWritten)
			if err != nil {
				t.Fatal(err)
			}
			if *update {
				if err := os.MkdirAll("testdata", 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(golden, []byte(sb.String()), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}

			// Assert
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(string(want), sb.String()); diff != "" {
				t.Error(diff)
			}
		})
	}
}

// TestWriteMarkdownSpellsWhatEachObligationReads pins, by hand, what the
// obligations of a report read.
func TestWriteMarkdownSpellsWhatEachObligationReads(t *testing.T) {
	testCases := map[string]struct {
		Diagram string
		Trace   []string
		Want    string
	}{
		"a sent field is the value the step holds, and no field of its own": {
			Diagram: "@startuml\nstate \"a\" as a\na : n ; n\n[*] --> a : $n' = 0\na --> a : out!n ; ; $n' = $n\nnote as channels\n  channel out : n\nend note\n' CSDF-POST-MODE predicate\n@enduml\n",
			Trace:   []string{"out!n", "out!n"},
			Want:    "Obligation: ∀ n@0 n@1. \"$_0 = 0\"(n@0) ∧ \"$_0 = $_1\"(n@1, n@0) → ∃ n'. \"$_0 = $_1\"(n', n@1)",
		},
		"a received field is a value of its step": {
			Diagram: "@startuml\nstate \"a\" as a\na : n ; n\n[*] --> a : $n' = 0\na --> a : in?k ; ; $n' = $k\nnote as channels\n  channel in : k\nend note\n' CSDF-POST-MODE predicate\n@enduml\n",
			Trace:   []string{"in?k", "in?k"},
			Want:    "Obligation: ∀ n@0 n@1 k#1. \"$_0 = 0\"(n@0) ∧ \"$_0 = $_1\"(n@1, k#1) → ∃ k n'. \"$_0 = $_1\"(n', k)",
		},
		"a quantifier a disjunct follows is parenthesised": {
			Diagram: "@startuml\nstate \"a\" as a\na : n ; n\nstate \"b\" as b\nb : n ; n\n[*] --> a : $n' = 0\na --> b : tau ; ; $n' = 1\na --> a : go ; ; $n' = 2\nb --> b : go ; ; $n' = $n\n' CSDF-POST-MODE predicate\n@enduml\n",
			Trace:   []string{"go"},
			Want:    "Obligation: ∀ n@0. \"$_0 = 0\"(n@0) → (∃ n'. \"$_0 = 1\"(n')) ∨ ∃ n'. \"$_0 = 2\"(n')",
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := step2test.MustRead(t, "test.puml", strings.NewReader(tc.Diagram))
			r := tracechk.Check(tracechk.ReadingMust, d, tracechk.Trace{Name: "trace.json", Events: tc.Trace})
			var sb strings.Builder

			// Execute
			err := tracechk.WriteMarkdown(&sb, d, r, tracechk.MustNewMode(tracechk.ReadingMust, tracechk.ExpectPresent), core.AsWritten)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(sb.String(), tc.Want) {
				t.Errorf("no %q in\n%s", tc.Want, sb.String())
			}
		})
	}
}
