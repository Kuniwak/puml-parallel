package coreio_test

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core/coretest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
)

// sameClauses compares diagrams by their meaning: clauses up to the names of
// what they bind, and edges whatever line they were read from.
var sameClauses = cmp.Options{
	cmp.Comparer(func(a, b clause.And) bool { return clause.AlphaEqual(a, b) }),
	whateverLine,
}

// whateverLine compares edges, the start edge and the end edges wherever
// they were drawn.
var whateverLine = cmp.Options{
	cmpopts.IgnoreFields(core.Edge{}, "Drawn"),
	cmpopts.IgnoreFields(core.End{}, "Drawn"),
	cmpopts.IgnoreFields(core.Diagram{}, "InitDrawn"),
}

func TestReadKeepsTheLineOfEachEdge(t *testing.T) {
	// Execute
	d, err := step2test.Read("test.puml", strings.NewReader("@startuml\nstate \"a\" as a\n[*] --> a\na --> a : x\n\na --> a : y\n' CSDF-POST-MODE predicate\n@enduml\n"))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if got := []int{d.InitDrawn[0].Line, d.Edges[0].Drawn[0].Line, d.Edges[1].Drawn[0].Line}; got[0] != 3 || got[1] != 4 || got[2] != 6 {
		t.Errorf("lines = %v, want [3 4 6]", got)
	}
}

func TestReadAuthoredReadsADiagram(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   func(t *testing.T) *core.Diagram
	}{
		{
			name: "states, variables, the start edge and edges",
			source: `@startuml
state "数えている" as s
s : x ; N
[*] --> s : $x' = 0
s --> s : inc!x ; $x < 1 ; $x' = $x + 1
s --> s : reset ; ; $x' = 0
note as channels
  channel inc : N
end note
' CSDF-POST-MODE predicate
@enduml
`,
			want: func(t *testing.T) *core.Diagram {
				return &core.Diagram{PostMode: core.PostModePredicate,
					Labels:   map[string]string{"s": "数えている"},
					States:   []string{"s"},
					Vars:     map[string][]string{"s": {"x"}},
					Types:    map[string]types.Type{"x": types.Named("N")},
					Channels: map[string][]types.Type{"inc": {types.Named("N")}},
					Init:     "s",
					InitPost: coretest.MustParse(t, "$x' = 0"),
					Edges: []core.Edge{
						{Src: "s", Dst: "s", Event: core.Event{Channel: "inc", Fields: []core.Field{{Send: true, Name: "x"}}},
							Guard: coretest.MustParse(t, "$x < 1"), Post: coretest.MustParse(t, "$x' = $x + 1")},
						{Src: "s", Dst: "s", Event: core.Event{Channel: "reset"},
							Post: coretest.MustParse(t, "$x' = 0")},
					},
				}
			},
		},
		{
			name: "received fields, a builtin and an end edge",
			source: `@startuml
state "a" as a
a : m ; K ⇸ V
state "b" as b
b : m ; K ⇸ V
[*] --> a : @empty(m')
a --> b : put?k?v ; @notin(k, m) ; @update(m', m, k, v)
b --> [*]
note as channels
  channel put : K.V
end note
' CSDF-POST-MODE predicate
@enduml
`,
			want: func(t *testing.T) *core.Diagram {
				return &core.Diagram{PostMode: core.PostModePredicate,
					States:   []string{"a", "b"},
					Vars:     map[string][]string{"a": {"m"}, "b": {"m"}},
					Types:    map[string]types.Type{"m": types.MapOf(types.Named("K"), types.Named("V"))},
					Channels: map[string][]types.Type{"put": {types.Named("K"), types.Named("V")}},
					Init:     "a",
					InitPost: coretest.MustParse(t, "@empty(m')"),
					Edges: []core.Edge{
						{Src: "a", Dst: "b", Event: core.Event{Channel: "put", Fields: []core.Field{{Name: "k"}, {Name: "v"}}},
							Guard: coretest.MustParse(t, "@notin(k, m)"), Post: coretest.MustParse(t, "@update(m', m, k, v)")},
					},
					Ends: []core.End{{Src: "b"}},
				}
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			want := c.want(t)

			// Execute
			got, err := step2test.ReadAuthored("test.puml", strings.NewReader(c.source))

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(want, got, sameClauses); diff != "" {
				t.Errorf("ReadAuthored (-want +got):\n%s", diff)
			}
		})
	}
}

func TestReadAuthoredReadsAnExistsAnAuthorWrote(t *testing.T) {
	// Setup
	source := `@startuml
state "s" as s
s : n ; N
[*] --> s : @exists(x : N) (@eq(n', x))
s --> s : a ; ; @exists(y : N) (@eq(n', y))
' CSDF-POST-MODE predicate
@enduml
`
	want := coretest.MustParse(t, "@exists(y : N) (@eq(n', y))")

	// Execute
	got, err := step2test.ReadAuthored("test.puml", strings.NewReader(source))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, got.Edges[0].Post, sameClauses); diff != "" {
		t.Errorf("ReadAuthored post (-want +got):\n%s", diff)
	}
}

func TestReadAuthoredRefuses(t *testing.T) {
	cases := []struct {
		name, source, want string
	}{
		{
			name: "an ∃ binding a state variable of the source",
			source: `@startuml
state "s" as s
s : n ; N
state "t" as t
t : m ; N
[*] --> s : @eq(n', 0)
s --> t : a ; ; @exists(n : N) (@eq(m', n))
' CSDF-POST-MODE predicate
@enduml
`,
			want: "the construct `exists` binds n, which is a state variable of s; give it another name",
		},
		{
			name: "an ∃ binding a state variable of the target",
			source: `@startuml
state "s" as s
s : n ; N
state "t" as t
t : m ; N
[*] --> s : @eq(n', 0)
s --> t : a ; ; @exists(m : N) (@eq(n, m))
' CSDF-POST-MODE predicate
@enduml
`,
			want: "the construct `exists` binds m, which is a state variable of t; give it another name",
		},
		{
			name: "an ∃ binding a field of the event",
			source: `@startuml
state "s" as s
s : n ; N
state "t" as t
t : m ; N
[*] --> s : @eq(n', 0)
s --> t : c?k ; ; @exists(k : N) (@eq(m', k))
note as channels
  channel c : N
end note
' CSDF-POST-MODE predicate
@enduml
`,
			want: "the construct `exists` binds k, which is a field of the event; give it another name",
		},
		{
			name: "an ∃ binding an environment function",
			source: `@startuml
state "s" as s
s : n ; N
state "t" as t
t : m ; N
[*] --> s : @eq(n', 0)
s --> t : a ; ; @exists(f : N) (@eq(m', f(n)))
' CSDF-POST-MODE predicate
@enduml
`,
			want: "the construct `exists` binds f, which is an environment function; give it another name",
		},
		{
			name: "an ∃ binding a state variable on the start edge",
			source: `@startuml
state "s" as s
s : n ; N
[*] --> s : @exists(n : N) (@eq(n, 0))
' CSDF-POST-MODE predicate
@enduml
`,
			want: "the construct `exists` binds n, which is a state variable of s; give it another name",
		},
		{
			name: "an edge whose ∃ binds a field, named by its line and event",
			source: `@startuml
state "s" as s
s : n ; N
[*] --> s : @eq(n', 0)
s --> s : c?k ; @exists(k : N) (@eq(n, k))
note as channels
  channel c : N
end note
' CSDF-POST-MODE predicate
@enduml
`,
			want: "test.puml:L5: s --> s : c?k: the construct `exists` binds k",
		},
		{
			name: "an ∃ binding a reserved word",
			source: `@startuml
state "s" as s
s : n ; N
state "t" as t
t : m ; N
[*] --> s : @eq(n', 0)
s --> t : a ; ; @exists(true : N) (@eq(m', 0))
' CSDF-POST-MODE predicate
@enduml
`,
			want: "true is a reserved word",
		},
		{
			name: "an ∃ shadowing an enclosing one",
			source: `@startuml
state "s" as s
s : n ; N
state "t" as t
t : m ; N
[*] --> s : @eq(n', 0)
s --> t : a ; ; @exists(x : N) (@exists(x : N) (@eq(m', x)))
' CSDF-POST-MODE predicate
@enduml
`,
			want: "x is bound by an enclosing @exists",
		},
		{
			name: "a tool word of the old vocabulary",
			source: `@startuml
state "s" as s
[*] --> s
s --> s : a ; @opaque
' CSDF-POST-MODE predicate
@enduml
`,
			want: "@opaque",
		},
		{
			name: "a name nothing binds, such as a literal written as a name",
			source: `@startuml
state "s" as s
s : n ; n
[*] --> s : @eq(n', 0)
s --> s : a ; @eq(n, zero)
' CSDF-POST-MODE predicate
@enduml
`,
			want: "the guard reads zero, which is no state variable of s, no field of the event and bound by no ∃",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Execute
			_, err := step2test.ReadAuthored("test.puml", strings.NewReader(c.source))

			// Assert
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("ReadAuthored: got %v, want an error containing %q", err, c.want)
			}
		})
	}
}

func TestReadReadsWhatToolsWrite(t *testing.T) {
	// Setup
	source := `@startuml
state "s" as s
[*] --> s
s --> s : a ; @exists(y : Y) ($y が大きい)
' CSDF-POST-MODE predicate
@enduml
`
	want := coretest.MustParse(t, "@exists(y : Y) ($y が大きい)")

	// Execute
	got, err := step2test.Read("test.puml", strings.NewReader(source))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if !clause.AlphaEqual(got.Edges[0].Guard, want) {
		t.Errorf("Read: the guard is %v, want %v", got.Edges[0].Guard, want)
	}
}

func TestReadHintsAtPromotionForAGlobalDiagram(t *testing.T) {
	// Setup
	src, err := os.ReadFile("../../examples/csdfpromote/RECEIPTS.puml")
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	_, err = step2test.Read("test.puml", bytes.NewReader(src))

	// Assert
	var hinted *csdf.PromotionHintError
	if !errors.As(err, &hinted) {
		t.Errorf("err = %v, want a *csdf.PromotionHintError", err)
	}
}

func TestReadRefusesAFieldReceivedOverAStateVariable(t *testing.T) {
	testCases := map[string]string{
		"of the source":      "@startuml\nstate \"a\" as a\na : k ; k\nstate \"b\" as b\n[*] --> a\na --> b : in?k\nnote as channels\n  channel in : k\nend note\n' CSDF-POST-MODE predicate\n@enduml\n",
		"of the destination": "@startuml\nstate \"a\" as a\nstate \"b\" as b\nb : k ; k\n[*] --> a\na --> b : in?k\nnote as channels\n  channel in : k\nend note\n' CSDF-POST-MODE predicate\n@enduml\n",
	}
	for name, src := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := step2test.Read("test.puml", strings.NewReader(src))

			// Assert
			if err == nil || !strings.Contains(err.Error(), "k") {
				t.Errorf("err = %v, want the field k refused", err)
			}
		})
	}
}

func TestReadTagsARefusedClauseWithTheLineOfItsEdge(t *testing.T) {
	// Execute: the clause on the fourth line is the old @opaque, which the
	// formula reader refuses after the parser has read past that line.
	_, err := step2test.Read("test.puml", strings.NewReader("@startuml\nstate \"s0\" as s0\n[*] --> s0\ns0 --> s0 : a ; @opaque\n\n' CSDF-POST-MODE predicate\n@enduml\n"))

	// Assert
	var parseErr *csdf.ParseError
	if !errors.As(err, &parseErr) {
		t.Fatalf("want a *csdf.ParseError, got %v", err)
	}
	if parseErr.Line != 4 {
		t.Errorf("line = %d, want 4", parseErr.Line)
	}
}

func TestReadAuthoredKeepsTheObservations(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   *core.Observation
	}{
		{
			name:   "none declared",
			source: "@startuml\nstate \"n\" as n\nstate \"a\" as a\na : x ; any\n[*] --> n\nn --> a : MAKE\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   nil,
		},
		{
			name:   "a view and a variable",
			source: "@startuml\n' CSDF-OBSERVE live = a\n' CSDF-OBSERVE x\nstate \"n\" as n\nstate \"a\" as a\na : x ; any\n[*] --> n\nn --> a : MAKE\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   &core.Observation{Observables: []core.Observable{{Name: "live", States: []string{"a"}}, {Name: "x"}}},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Execute
			d, err := step2test.ReadAuthored("test.puml", strings.NewReader(c.source))

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(c.want, d.Observes); diff != "" {
				t.Errorf("Observes (-want +got):\n%s", diff)
			}
		})
	}
}

// TestReadThePostMode reads the post mode a diagram records: Read keeps
// predicate and refuses next-state-func, which ReadBytesTree, accepting
// every post mode, keeps.
func TestReadThePostMode(t *testing.T) {
	const nextStateFunc = `@startuml
' CSDF-POST-MODE next-state-func
state "s" as s
s : n ; int
[*] --> s : Init
s --> s : inc ; ; Inc
@enduml
`
	readTool := func(source string) (*core.Diagram, error) {
		return coreio.Read("test.puml", strings.NewReader(source))
	}
	readBytesTree := func(source string) (*core.Diagram, error) {
		_, d, err := coreio.ReadBytesTree("test.puml", strings.NewReader(source), coreio.NoLift, core.AllPostModes)
		return d, err
	}
	cases := map[string]struct {
		read    func(string) (*core.Diagram, error)
		source  string
		want    core.PostMode
		wantErr string
	}{
		"Read keeps predicate": {
			read:   readTool,
			source: "@startuml\n' CSDF-POST-MODE predicate\nstate \"s\" as s\n[*] --> s\n@enduml\n",
			want:   core.PostModePredicate,
		},
		"Read refuses next-state-func": {
			read:    readTool,
			source:  nextStateFunc,
			wantErr: "the CSDF-POST-MODE next-state-func at line 2 is not supported yet: this tool reads every post as a predicate",
		},
		"ReadBytesTree keeps next-state-func": {
			read:   readBytesTree,
			source: nextStateFunc,
			want:   core.PostModeNextStateFunc,
		},
		"ReadBytesTree reads a diagram recording none in next-state-func": {
			read:   readBytesTree,
			source: "@startuml\nstate \"s\" as s\n[*] --> s\n@enduml\n",
			want:   core.PostModeNextStateFunc,
		},
		"Read refuses a diagram recording none, naming the directive of predicate posts": {
			read:    readTool,
			source:  "@startuml\nstate \"s\" as s\n[*] --> s\n@enduml\n",
			wantErr: "the diagram records no CSDF-POST-MODE, so it is in the post mode next-state-func, which this tool does not read yet: this tool reads every post as a predicate; a diagram in predicate posts says so by \"' CSDF-POST-MODE predicate\", which csdflint -rewrite writes",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := c.read(c.source)

			// Assert
			if c.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), c.wantErr) {
					t.Errorf("error = %v, want it to contain %q", err, c.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.PostMode != c.want {
				t.Errorf("PostMode is %q, want %q", got.PostMode, c.want)
			}
		})
	}
}

func TestReadRefusesAFamilyItCannotTellWhatAnInstanceIs(t *testing.T) {
	const block = `  state "users : (k : UserId) ⇸ User" as runningUsers <<family>>`
	cases := map[string]struct {
		source, want string
	}{
		"a map no state declares": {
			source: "@startuml\nstate \"running\" as running {\n" + block + " {\n    state \"n\" as n\n    [*] --> n\n  }\n}\n[*] --> running\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "which no state declares",
		},
		"no block writing the local diagram": {
			source: "@startuml\nstate \"running\" as running {\n  running : users ; UserId ⇸ User\n" + block + "\n}\n[*] --> running\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "no <<family>> block of users writes its local diagram",
		},
		"an edge between local states": {
			source: "@startuml\nstate \"running\" as running {\n  running : users ; UserId ⇸ User\n" + block + " {\n    state \"n\" as n\n    state \"o\" as o\n    [*] --> n\n    n --> o : go\n  }\n}\n[*] --> running\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "holds its local states, their variables, its start edge and its observation only",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := step2test.Read("test.puml", strings.NewReader(c.source))

			// Assert
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("err = %v, want one saying %q", err, c.want)
			}
		})
	}
}

func TestReadRecordsWhereEachEdgeWasDrawn(t *testing.T) {
	// Setup
	source := "@startuml\nstate \"s\" as s\nstate \"t\" as t\n[*] --> s\ns --> t : a\nt --> [*]\n' CSDF-POST-MODE predicate\n@enduml\n"
	at := func(line int) []core.Position { return []core.Position{{File: "dir/a.puml", Line: line}} }

	// Execute
	d, err := coreio.Read("dir/a.puml", strings.NewReader(source))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(at(4), d.InitDrawn); diff != "" {
		t.Errorf("the start edge (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(at(5), d.Edges[0].Drawn); diff != "" {
		t.Errorf("the edge (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(at(6), d.Ends[0].Drawn); diff != "" {
		t.Errorf("the end edge (-want +got):\n%s", diff)
	}
}

func TestReadRefusesADiagramBreakingARuleOfWellFormed(t *testing.T) {
	tests := map[string]struct {
		source, want string
	}{
		"an edge into a state not declared": {
			source: "@startuml\nstate \"A\" as A\n[*] --> A\nA --> B : a\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "no state B, which the edge on a names",
		},
		"two edges alike, named by their lines": {
			source: "@startuml\nstate \"A\" as A\nstate \"B\" as B\n[*] --> A\nA --> B : p ; $x > 0\nB --> A : q\nA --> B : p ; $x > 0\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "A --> B : p (a.puml:L5) and A --> B : p (a.puml:L7) are two edges alike",
		},
		"two end edges from one state, named by their lines": {
			source: "@startuml\nstate \"A\" as A\nstate \"C\" as C\n[*] --> A\nA --> C : r\nC --> [*]\nC --> [*]\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "the end edge from C (a.puml:L6) and the end edge from C (a.puml:L7) are two edges alike",
		},
		"an end edge from a state not declared": {
			source: "@startuml\nstate \"A\" as A\n[*] --> A\nB --> [*]\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "no state B, which an end edge leaves",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := coreio.Read("a.puml", strings.NewReader(tt.source))

			// Assert
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %v, want one saying %q", err, tt.want)
			}
		})
	}
}
