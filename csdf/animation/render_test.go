package animation

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"

	"github.com/google/go-cmp/cmp"
)

func TestRenderStateValuePrompt(t *testing.T) {
	tests := map[string]struct {
		source  string
		pending func(t *testing.T, s *Session) Pending
		want    string
	}{
		"the start state": {
			source:  twoStateDiagram,
			pending: func(t *testing.T, s *Session) Pending { return s.Pending() },
			want: "" +
				"State: (none)\n" +
				"\n" +
				"Guard:\n" +
				"  (none)\n" +
				"\n" +
				"Post State Group:\n" +
				"  Initial\n" +
				"    count'\n" +
				"\n" +
				"Post Condition:\n" +
				"  $count' = 0\n" +
				"\n" +
				"Enter 1 value as a JSON array in declaration order: [<count>].\n" +
				"\n",
		},
		"a transition of builtins, printed canonically, a conjunct to a line": {
			source: builtinsDiagram,
			pending: func(t *testing.T, s *Session) Pending {
				if _, err := s.EnterValues(`[{}, 0]`); err != nil {
					t.Fatal(err)
				}
				if err := s.Select(0); err != nil {
					t.Fatal(err)
				}
				return s.Pending()
			},
			want: "" +
				"State: Open\n" +
				"  m = {}\n" +
				"  k = 0\n" +
				"\n" +
				"Guard:\n" +
				"  @notin(m, x)\n" +
				"  @ne(x, k)\n" +
				"\n" +
				"Post State Group:\n" +
				"  Open\n" +
				"    m'\n" +
				"    k'\n" +
				"\n" +
				"Post Condition:\n" +
				"  @update(m', m, x, 1)\n" +
				"  @eq(k', x)\n" +
				"\n" +
				"Enter 2 values as a JSON array in declaration order: [<m>, <k>].\n" +
				"\n",
		},
		"a post that keeps every variable, which a section lists in place of the post": {
			source: keepingDiagram,
			pending: func(t *testing.T, s *Session) Pending {
				if _, err := s.EnterValues(`[0, 0]`); err != nil {
					t.Fatal(err)
				}
				if err := s.Select(1); err != nil {
					t.Fatal(err)
				}
				return s.Pending()
			},
			want: "" +
				"State: Idle\n" +
				"  n = 0\n" +
				"  m = 0\n" +
				"\n" +
				"Guard:\n" +
				"  (none)\n" +
				"\n" +
				"Post State Group:\n" +
				"  Idle\n" +
				"    n'\n" +
				"    m'\n" +
				"\n" +
				"Kept:\n" +
				"  n, m\n" +
				"\n" +
				"Enter 2 values as a JSON array in declaration order: [<n>, <m>].\n" +
				"\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			session := newSession(t, tt.source)
			pending := tt.pending(t, session)
			var buf bytes.Buffer

			// Execute
			RenderStateValuePrompt(&buf, session.Diagram(), displayOf(t, session.Diagram()), pending)

			// Assert
			if diff := cmp.Diff(tt.want, buf.String()); diff != "" {
				t.Errorf("RenderStateValuePrompt() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestRenderStateValuePromptShowsWhatAnInstanceOfAFamilyHolds(t *testing.T) {
	// Setup
	session, err := NewSession(promotedDiagram(), NoSuggester{})
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer

	// Execute
	RenderStateValuePrompt(&buf, session.Diagram(), displayOf(t, session.Diagram()), session.Pending())

	// Assert
	want := "" +
		"State: (none)\n" +
		"\n" +
		"Guard:\n" +
		"  (none)\n" +
		"\n" +
		"Post State Group:\n" +
		"  G\n" +
		"    members', a map from IDs to instances {\"at\": <state>, \"fields\": {...}}:\n" +
		"      at opened, holding count\n" +
		"      at closed, holding nothing\n" +
		"    total'\n" +
		"\n" +
		"Post Condition:\n" +
		"  (none)\n" +
		"\n" +
		"Enter 2 values as a JSON array in declaration order: [<members>, <total>].\n" +
		"\n"
	if diff := cmp.Diff(want, buf.String()); diff != "" {
		t.Errorf("RenderStateValuePrompt() mismatch (-want +got):\n%s", diff)
	}
}

func TestRenderState(t *testing.T) {
	tests := map[string]struct {
		source string
		values string
		want   string
	}{
		"a state with transitions": {
			source: twoStateDiagram,
			values: "[2]",
			want: "" +
				"State: Initial\n" +
				"\n" +
				"Values:\n" +
				"  count = 2\n" +
				"\n" +
				"Transitions:\n" +
				"  [0] insert?coin -> Done\n" +
				"      Guard: $count >= 0\n" +
				"      Post: $result' is done\n" +
				"\n",
		},
		"a transition of conjunctions, a conjunct to a line": {
			source: builtinsDiagram,
			values: "[{}, 0]",
			want: "" +
				"State: Open\n" +
				"\n" +
				"Values:\n" +
				"  m = {}\n" +
				"  k = 0\n" +
				"\n" +
				"Transitions:\n" +
				"  [0] put?x -> Open\n" +
				"      Guard: @notin(m, x)\n" +
				"             @ne(x, k)\n" +
				"      Post: @update(m', m, x, 1)\n" +
				"            @eq(k', x)\n" +
				"\n",
		},
		"a post that keeps a variable, which a row of its own lists": {
			source: keepingDiagram,
			values: "[0, 0]",
			want: "" +
				"State: Idle\n" +
				"\n" +
				"Values:\n" +
				"  n = 0\n" +
				"  m = 0\n" +
				"\n" +
				"Transitions:\n" +
				"  [0] tick -> Idle\n" +
				"      Guard: @ne(n, 1)\n" +
				"      Post: @eq(n', 1)\n" +
				"      Kept: m\n" +
				"\n" +
				"  [1] stay -> Idle\n" +
				"      Guard: (none)\n" +
				"      Kept: n, m\n" +
				"\n",
		},
		"a state whose only exit is an end edge, which is no deadlock": {
			source: endingDiagram,
			values: "[0]",
			want: "" +
				"State: Idle\n" +
				"\n" +
				"Values:\n" +
				"  a = 0\n" +
				"\n" +
				"Ends:\n" +
				"  [0] end the run\n" +
				"      Guard: @eq(a, a)\n" +
				"\n",
		},
		"a state with a transition and an end edge": {
			source: "@startuml\nstate \"Idle\" as s0\n[*] --> s0\ns0 --> s0 : tick\ns0 --> [*]\n@enduml\n",
			values: "[]",
			want: "" +
				"State: Idle\n" +
				"\n" +
				"Values:\n" +
				"  (none)\n" +
				"\n" +
				"Transitions:\n" +
				"  [0] tick -> Idle\n" +
				"      Guard: (none)\n" +
				"      Post: (none)\n" +
				"\n" +
				"Ends:\n" +
				"  [0] end the run\n" +
				"      Guard: (none)\n" +
				"\n",
		},
		"a deadlock": {
			source: "@startuml\nstate \"End\" as e\n[*] --> e\n@enduml\n",
			values: "[]",
			want: "" +
				"State: End\n" +
				"Values:\n" +
				"  (none)\n" +
				"\n" +
				"Deadlock: no outgoing transitions.\n" +
				"\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			session := newSession(t, tt.source)
			state, err := session.EnterValues(tt.values)
			if err != nil {
				t.Fatal(err)
			}
			var buf bytes.Buffer

			// Execute
			RenderState(&buf, session.Diagram(), displayOf(t, session.Diagram()), state)

			// Assert
			if diff := cmp.Diff(tt.want, buf.String()); diff != "" {
				t.Errorf("RenderState() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestRenderEnded(t *testing.T) {
	// Setup
	var buf bytes.Buffer

	// Execute
	RenderEnded(&buf, State{ID: "s0", Name: "Idle"})

	// Assert
	want := "Ended: the run terminates at Idle. Jump to a history entry (j INDEX) to go on.\n\n"
	if diff := cmp.Diff(want, buf.String()); diff != "" {
		t.Error(diff)
	}
}

func TestRenderTrace(t *testing.T) {
	// Setup
	var buf bytes.Buffer

	// Execute
	RenderTrace(&buf, []string{"submit?order", "approve"})

	// Assert
	want := "" +
		"Trace:\n" +
		"  [\n" +
		`    "submit?order",` + "\n" +
		`    "approve"` + "\n" +
		"  ]\n" +
		"\n"
	if diff := cmp.Diff(want, buf.String()); diff != "" {
		t.Error(diff)
	}
}

func TestRenderHelp(t *testing.T) {
	// Setup
	var buf bytes.Buffer

	// Execute
	RenderHelp(&buf)

	// Assert
	want := "" +
		"Commands:\n" +
		"  l         list the current state and transitions\n" +
		"  t         display the current trace\n" +
		"  h         display history\n" +
		"  s INDEX   select a transition\n" +
		"  e INDEX   take an end edge: the run terminates\n" +
		"  j INDEX   jump to a history entry\n" +
		"  ?, help   display this help\n" +
		"\n"
	if diff := cmp.Diff(want, buf.String()); diff != "" {
		t.Error(diff)
	}
}

func TestRenderStateValuePromptShouldShowTheClausesOfItsEdgeAsTheDisplayGivenWritesThem(t *testing.T) {
	upper := func(f clause.And, _ core.Role, _ *core.Language) (clause.And, error) {
		return clause.MapConjuncts(f, func(c clause.Formula) (clause.Formula, error) {
			text := strings.ToUpper(ClauseText(clause.And{Conjuncts: []clause.Formula{c}}))
			return clause.Atom{Parts: []clause.Part{clause.Text(text)}}, nil
		})
	}
	tests := map[string]struct {
		pending func(t *testing.T, s *Session) Pending
		want    []string
	}{
		"the start edge": {
			pending: func(t *testing.T, s *Session) Pending { return s.Pending() },
			want:    []string{"Guard:\n  (none)\n", "Post Condition:\n  @EQ(K', 0)\n"},
		},
		"an edge": {
			pending: func(t *testing.T, s *Session) Pending {
				if _, err := s.EnterValues(`[{}, 0]`); err != nil {
					t.Fatal(err)
				}
				if err := s.Select(0); err != nil {
					t.Fatal(err)
				}
				return s.Pending()
			},
			want: []string{"Guard:\n  @NOTIN(M, X)\n  @NE(X, K)\n", "Post Condition:\n  @UPDATE(M', M, X, 1)\n  @EQ(K', X)\n"},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			session := newSession(t, builtinsDiagram)
			shown, err := core.SpellDiagram(session.Diagram(), upper)
			if err != nil {
				t.Fatal(err)
			}
			display, err := DisplayOf(session.Diagram(), shown, upper)
			if err != nil {
				t.Fatal(err)
			}
			pending := tt.pending(t, session)
			var buf bytes.Buffer

			// Execute
			RenderStateValuePrompt(&buf, session.Diagram(), display, pending)

			// Assert
			for _, want := range tt.want {
				if !strings.Contains(buf.String(), want) {
					t.Errorf("RenderStateValuePrompt() does not contain %q:\n%s", want, buf.String())
				}
			}
		})
	}
}

// keepingDiagram has an edge whose post keeps a variable and one whose post
// keeps them all.
const keepingDiagram = `@startuml
state "Idle" as s0
s0 : n ; n
s0 : m ; m
[*] --> s0 : @eq(n', 0) ∧ @eq(m', 0)
s0 --> s0 : tick ; @ne(n, 1) ; @eq(n', 1) ∧ @eq(m', m)
s0 --> s0 : stay ; ; @eq(n', n) ∧ @eq(m, m')
@enduml
`

// displayOf is the Display of d, its clauses shown as written.
func displayOf(t *testing.T, d *core.Diagram) *Display {
	t.Helper()
	shown, err := core.SpellDiagram(d, core.AsWritten)
	if err != nil {
		t.Fatal(err)
	}
	display, err := DisplayOf(d, shown, core.AsWritten)
	if err != nil {
		t.Fatal(err)
	}
	return display
}
