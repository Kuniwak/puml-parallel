package coreio_test

import (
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

// written are diagrams with the text Write writes of them.
func written(t *testing.T) []struct {
	name string
	d    *core.Diagram
	want string
} {
	return []struct {
		name string
		d    *core.Diagram
		want string
	}{
		{
			name: "end edges from several states, as PlantUML writes them",
			d: &core.Diagram{PostMode: core.PostModePredicate,
				States: []string{"a", "b", "c"},
				Vars:   map[string][]string{},
				Init:   "a",
				Edges:  []core.Edge{{Src: "a", Dst: "b", Event: core.Event{Channel: "e"}}, {Src: "a", Dst: "c", Event: core.Event{Channel: "f"}}},
				Ends:   []core.End{{Src: "b"}, {Src: "c"}},
			},
			want: `@startuml
state "a" as a
state "b" as b
state "c" as c
[*] --> a
a --> b : e
a --> c : f
b --> [*]
c --> [*]
' CSDF-POST-MODE predicate
@enduml
`,
		},
		{
			name: "observations",
			d: &core.Diagram{PostMode: core.PostModePredicate,
				States:   []string{"n", "a", "b"},
				Vars:     map[string][]string{"a": {"x"}, "b": {"x", "y"}},
				Types:    map[string]types.Type{"x": types.Named("N"), "y": types.Named("N")},
				Init:     "n",
				Edges:    []core.Edge{{Src: "n", Dst: "a", Event: core.Event{Channel: "make"}, Post: coretest.MustParse(t, "$x' = 0")}},
				Observes: &core.Observation{Observables: []core.Observable{{Name: "live", States: []string{"a", "b"}}, {Name: "y"}, {Name: "first", States: []string{"a"}}, {Name: "x"}}},
			},
			want: `@startuml
' CSDF-OBSERVE live = a, b
' CSDF-OBSERVE y
' CSDF-OBSERVE first = a
' CSDF-OBSERVE x
state "n" as n
state "a" as a
a : x ; N
state "b" as b
b : x ; N
b : y ; N
[*] --> n
n --> a : make ; ; $x' = 0
' CSDF-POST-MODE predicate
@enduml
`,
		},
		{
			name: "a family, written in the state its block is in",
			d: &core.Diagram{PostMode: core.PostModePredicate,
				States: []string{"running"},
				Vars:   map[string][]string{"running": {"users"}},
				Types:  map[string]types.Type{"users": types.MapOf(types.Named("UserId"), types.Named("User"))},
				Init:   "running",
				Families: []core.FamilyStates{{
					Map: "users", Key: "k", KeyType: types.Named("UserId"),
					Init: "uNone", States: []string{"uNone", "uOn"},
					Vars:   map[string][]string{"uOn": {"x"}},
					Types:  map[string]types.Type{"x": types.Named("N")},
					Blocks: map[string]string{"running": "runningUsers"},
					Labels: map[string]string{"uOn": "On"},
				}},
			},
			want: `@startuml
state "running" as running {
  running : users ; UserId ⇸ User
  state "users : (k : UserId) ⇸ User" as runningUsers <<family>> {
    state "uNone" as uNone
    state "On" as uOn
    uOn : x ; N
    [*] --> uNone
  }
}
[*] --> running
' CSDF-POST-MODE predicate
@enduml
`,
		},
		{
			name: "a view of no state",
			d: &core.Diagram{PostMode: core.PostModePredicate,
				States:   []string{"a"},
				Vars:     map[string][]string{},
				Init:     "a",
				Observes: &core.Observation{Observables: []core.Observable{{Name: "v", States: []string{}}}},
			},
			want: `@startuml
' CSDF-OBSERVE v =
state "a" as a
[*] --> a
' CSDF-POST-MODE predicate
@enduml
`,
		},
		{
			name: "states, variables, the start edge and edges",
			d: &core.Diagram{PostMode: core.PostModePredicate,
				States:   []string{"s"},
				Vars:     map[string][]string{"s": {"x"}},
				Types:    map[string]types.Type{"x": types.Named("N")},
				Channels: map[string][]types.Type{"inc": {types.Named("N")}},
				Init:     "s",
				InitPost: coretest.MustParse(t, "$x' = 0"),
				Edges: []core.Edge{
					{Src: "s", Dst: "s", Event: core.Event{Channel: "inc", Fields: []core.Field{{Send: true, Name: "x"}}},
						Guard: coretest.MustParse(t, "$x < 1"), Post: coretest.MustParse(t, "$x' = $x + 1")},
					{Src: "s", Dst: "s", Event: core.Event{Channel: "reset"}, Post: coretest.MustParse(t, "$x' = 0")},
					{Src: "s", Dst: "s", Event: core.Event{Channel: "look"}, Guard: coretest.MustParse(t, "$x ; は 0")},
				},
			},
			want: `@startuml
state "s" as s
s : x ; N
[*] --> s : $x' = 0
s --> s : inc!x ; $x < 1 ; $x' = $x + 1
s --> s : reset ; ; $x' = 0
s --> s : look ; $x \; は 0
note as channels
  channel inc : N
end note
' CSDF-POST-MODE predicate
@enduml
`,
		},
		{
			name: "∃, received fields and an end edge",
			d: &core.Diagram{PostMode: core.PostModePredicate,
				States:   []string{"a", "b"},
				Vars:     map[string][]string{},
				Channels: map[string][]types.Type{"put": {types.Named("K")}},
				Init:     "a",
				Edges: []core.Edge{
					{Src: "a", Dst: "b", Event: core.Event{Channel: "put", Fields: []core.Field{{Name: "k"}}},
						Guard: coretest.MustParse(t, "@exists(y : Y) ($y < $k)")},
				},
				Ends: []core.End{{Src: "b"}},
			},
			want: `@startuml
state "a" as a
state "b" as b
[*] --> a
a --> b : put?k ; @exists(y : Y) ($y < $k)
b --> [*]
note as channels
  channel put : K
end note
' CSDF-POST-MODE predicate
@enduml
`,
		},
		{
			name: "an assume note",
			d: &core.Diagram{PostMode: core.PostModePredicate,
				States:  []string{"s"},
				Vars:    map[string][]string{},
				Init:    "s",
				Edges:   []core.Edge{{Src: "s", Dst: "s", Event: core.Event{Channel: "a"}}},
				Assumes: []core.Assumption{{ID: "fair", Text: "いずれ a が起きる"}},
			},
			want: `@startuml
state "s" as s
[*] --> s
s --> s : a
note as fair
  assume いずれ a が起きる
end note
' CSDF-POST-MODE predicate
@enduml
`,
		},
		{
			name: "a title and states labelled apart from their IDs",
			d: &core.Diagram{PostMode: core.PostModePredicate,
				Name:   "auto-generated-by: csdfparallel a.puml b.puml",
				States: []string{"s0_s0", "s1_s0"},
				Labels: map[string]string{"s0_s0": "(s0, s0)", "s1_s0": "(s1, s0)"},
				Vars:   map[string][]string{},
				Init:   "s0_s0",
				Edges:  []core.Edge{{Src: "s0_s0", Dst: "s1_s0", Event: core.Event{Channel: "go"}}},
			},
			want: `@startuml auto-generated-by: csdfparallel a.puml b.puml
state "(s0, s0)" as s0_s0
state "(s1, s0)" as s1_s0
[*] --> s0_s0
s0_s0 --> s1_s0 : go
' CSDF-POST-MODE predicate
@enduml
`,
		},
		{
			name: "declared types and channels",
			d: &core.Diagram{PostMode: core.PostModePredicate,
				States:   []string{"s"},
				Vars:     map[string][]string{"s": {"m", "x"}},
				Types:    map[string]types.Type{"m": types.MapOf(types.Named("K"), types.Named("V")), "x": types.AnyType},
				Channels: map[string][]types.Type{"put": {types.Named("K"), types.MapOf(types.Named("K"), types.Named("V"))}, "stop": {}},
				Init:     "s",
				Edges:    []core.Edge{{Src: "s", Dst: "s", Event: core.Event{Channel: "stop"}}},
			},
			want: `@startuml
state "s" as s
s : m ; K ⇸ V
s : x ; any
[*] --> s
s --> s : stop
note as channels
  channel put : K.(K ⇸ V)
  channel stop
end note
' CSDF-POST-MODE predicate
@enduml
`,
		},
		{
			name: "states in an order of their own",
			d: &core.Diagram{PostMode: core.PostModePredicate,
				States: []string{"z", "a"},
				Vars:   map[string][]string{"z": {"x"}},
				Types:  map[string]types.Type{"x": types.Named("N")},
				Init:   "a",
				Edges:  []core.Edge{{Src: "a", Dst: "z", Event: core.Event{Channel: "go"}}},
			},
			want: `@startuml
state "z" as z
z : x ; N
state "a" as a
[*] --> a
a --> z : go
' CSDF-POST-MODE predicate
@enduml
`,
		},
	}
}

func TestWrite(t *testing.T) {
	for _, c := range written(t) {
		t.Run(c.name, func(t *testing.T) {
			// Execute
			got, err := coreio.Write(c.d)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(c.want, got, whateverLine); diff != "" {
				t.Errorf("Write (-want +got):\n%s", diff)
			}
		})
	}
}

// TestReadOfWriteIsTheDiagram reads back what Write wrote: Read keeps the
// order the states are written in, and gives Vars even when it is empty.
func TestReadOfWriteIsTheDiagram(t *testing.T) {
	for _, c := range written(t) {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			text := c.want

			// Execute
			got, err := step2test.Read("test.puml", strings.NewReader(text))

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(c.d, got, sameClauses); diff != "" {
				t.Errorf("step2test.Read(Write(d)) (-d +got):\n%s", diff)
			}
		})
	}
}

// hintedApply is Step($v) keeping v unchanged.
func hintedApply(v string) clause.Apply {
	return clause.Apply{
		Post:      clause.Atom{Parts: []clause.Part{clause.Text("Step("), clause.Hole{Term: clause.Free{Name: v}}, clause.Text(")")}},
		Out:       []clause.Output{{Var: clause.Free{Name: v, Primed: true}, Key: v}},
		Unchanged: []clause.Term{clause.Free{Name: v}},
	}
}

func TestWriteRefuses(t *testing.T) {
	cases := []struct {
		name string
		d    *core.Diagram
		want string
	}{
		{
			name: "two applies holding hints in one post, which a composition gives, not written yet",
			d: &core.Diagram{States: []string{"a"}, Vars: map[string][]string{"a": {"n"}}, Types: map[string]types.Type{"n": types.Named("N")}, Init: "a", PostMode: core.PostModeNextStateFunc,
				Edges: []core.Edge{{Src: "a", Dst: "a", Event: core.Event{Channel: "c"}, Post: clause.And{Conjuncts: []clause.Formula{hintedApply("n"), hintedApply("m")}}}}},
			want: "a --> a : c: the hints of 2 next-state functions on one edge are not written yet",
		},
		{
			name: "a label holding a line break, which a state name cannot write",
			d:    &core.Diagram{PostMode: core.PostModePredicate, States: []string{"a"}, Init: "a", Labels: map[string]string{"a": "x\ny"}},
			want: `the label "x\ny" of the state a holds a control character, which a state name cannot`,
		},
		{
			name: "a family no state has a block of, in a diagram whose start state is none of its states",
			d: &core.Diagram{PostMode: core.PostModePredicate,
				States: []string{"a"}, Init: "z",
				Families: []core.FamilyStates{{Map: "xs", Key: "k", KeyType: types.Named("K"), Init: "n", States: []string{"n"}, Vars: map[string][]string{}}},
			},
			want: `no state has a block of the family xs, and the start state "z" is none of the states to write one in`,
		},
		{
			name: "a diagram a tool built naming no post mode, which no CSDF-POST-MODE line could record",
			d:    &core.Diagram{States: []string{"a"}, Init: "a", Vars: map[string][]string{}},
			want: "names no post mode",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Execute
			_, err := coreio.Write(c.d)

			// Assert
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Write: got %v, want an error containing %q", err, c.want)
			}
		})
	}
}

// TestReadOfWriteKeepsWhatPlantUMLWouldReadAsMarkup writes a backslash, and
// what would be markup of Creole, escaped, so that PlantUML draws it, and
// Read reads it, as the diagram holds it; a marker that would close in
// another part of a label is escaped too, as PlantUML draws the line whole.
func TestReadOfWriteKeepsWhatPlantUMLWouldReadAsMarkup(t *testing.T) {
	cases := []struct {
		name  string
		d     *core.Diagram
		holds []string
	}{
		{
			name:  "a label with the backslashes PlantUML reads escaped",
			d:     &core.Diagram{PostMode: core.PostModePredicate, States: []string{"a"}, Init: "a", Labels: map[string]string{"a": `P \ {a} ✓ τ \t`}},
			holds: []string{`state "P \ {a} ✓ τ &#92;t" as a` + "\n"},
		},
		{
			name:  "a label that holds markup",
			d:     &core.Diagram{PostMode: core.PostModePredicate, States: []string{"a"}, Init: "a", Labels: map[string]string{"a": `* say "hi" P[[a <- b]] __x__ a\nb \~`}},
			holds: []string{`state "&#42; say &#34;hi&#34; P~[[a <- b]] ~__x__ a&#92;nb &#92;~" as a` + "\n"},
		},
		{
			name: "an edge label that holds markup",
			d: &core.Diagram{PostMode: core.PostModePredicate,
				States:   []string{"a", "e"},
				Vars:     map[string][]string{"a": {"x"}, "e": {"x"}},
				Types:    map[string]types.Type{"x": types.Named("N")},
				Init:     "a",
				InitPost: coretest.MustParse(t, "-$x' = 1"),
				Edges: []core.Edge{{Src: "a", Dst: "e", Event: core.Event{Channel: "b__c__d"},
					Guard: coretest.MustParse(t, "f($x ** 2 ** 3)"), Post: coretest.MustParse(t, "g($x' // 2 // 3)")}},
				Ends:    []core.End{{Src: "e"}},
				Assumes: []core.Assumption{{ID: "fair", Text: "x ** 2 ** 3"}},
			},
			holds: []string{
				"[*] --> a : &#45;$x' = 1\n",
				"a --> e : b~__c__d ; f($x ~** 2 ** 3) ; g($x' ~// 2 // 3)\n",
				"  assume x ~** 2 ** 3\n",
			},
		},
		{
			name: "the backslashes of a clause, its escaped ; and backslash among them",
			d: &core.Diagram{PostMode: core.PostModePredicate,
				States: []string{"a"},
				Vars:   map[string][]string{"a": {"x"}},
				Types:  map[string]types.Type{"x": types.Named("N")},
				Init:   "a",
				Edges: []core.Edge{{Src: "a", Dst: "a", Event: core.Event{Channel: "e"},
					Guard: coretest.MustParse(t, `g(a\;b, $x)`), Post: coretest.MustParse(t, `h(c\\, \t, $x')`)}},
			},
			holds: []string{`a --> a : e ; g(a\;b, $x) ; h(c\, &#92;t, $x')` + "\n"},
		},
		{
			name: "a state variable and its type that hold markup",
			d: &core.Diagram{PostMode: core.PostModePredicate,
				States: []string{"a"},
				Vars:   map[string][]string{"a": {"b__c"}},
				Types:  map[string]types.Type{"b__c": types.Named("D__E")},
				Init:   "a",
			},
			holds: []string{"a : b~__c ; D__E\n"},
		},
		{
			name: "a marker that would close in another part of the label",
			d: &core.Diagram{PostMode: core.PostModePredicate,
				States: []string{"a"},
				Vars:   map[string][]string{"a": {"x"}},
				Types:  map[string]types.Type{"x": types.Named("N")},
				Init:   "a",
				Edges: []core.Edge{{Src: "a", Dst: "a", Event: core.Event{Channel: "b__c"},
					Guard: coretest.MustParse(t, "f(d__e)")}},
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Execute
			text, err := coreio.Write(c.d)
			if err != nil {
				t.Fatalf("Write: %v", err)
			}
			back, err := step2test.Read("test.puml", strings.NewReader(text))

			// Assert
			if err != nil {
				t.Fatalf("Read: %v\n%s", err, text)
			}
			for _, want := range c.holds {
				if !strings.Contains(text, want) {
					t.Errorf("Write = %q, want it to hold %q", text, want)
				}
			}
			if diff := cmp.Diff(c.d, back, sameClauses, whateverLine, cmpopts.EquateEmpty()); diff != "" {
				t.Errorf("Read of Write (-want +got):\n%s", diff)
			}
		})
	}
}

func TestReadOfWriteKeepsAnInputFunction(t *testing.T) {
	// Setup
	d := &core.Diagram{PostMode: core.PostModePredicate, States: []string{"a"}, Vars: map[string][]string{"a": {"n"}}, Init: "a",
		Edges: []core.Edge{{Src: "a", Dst: "a", Event: core.Event{Channel: "c", Fields: []core.Field{{Name: "x"}}},
			Guard: clause.And{Conjuncts: []clause.Formula{clause.Builtin{Op: clause.OpInputs, Function: "Jobs", Inputs: 1, Args: []clause.Term{clause.Free{Name: "n"}, clause.Free{Name: "x"}}}}}}},
		Channels: map[string][]types.Type{"c": {types.Named("X")}}, Types: map[string]types.Type{"n": types.Named("N")}}

	// Execute
	text, err := coreio.Write(d)
	if err != nil {
		t.Fatal(err)
	}
	got, err := step2test.Read("test.puml", strings.NewReader(text))

	// Assert
	if err != nil {
		t.Fatalf("step2test.Read(%q): %v", text, err)
	}
	if !strings.HasSuffix(text, "' CSDF-POST-MODE predicate\n@enduml\n") || !strings.Contains(text, "a --> a : c?x ; @inputs(Jobs | n | x)") {
		t.Errorf("Write = %q, want the @inputs in the guard", text)
	}
	if diff := cmp.Diff(d.Edges[0].Guard, got.Edges[0].Guard); diff != "" {
		t.Errorf("step2test.Read(Write(d)) guard mismatch (-want +got):\n%s", diff)
	}
}

func TestReadOfWriteKeepsTheHintsOfAnEdge(t *testing.T) {
	// Setup
	d, err := readNextStateFuncs(strings.Replace(hintedSource("' CSDF-HINT-UNCHANGED total\n' CSDF-HINT-COPIES last <- count\n' CSDF-HINT-READS last: $count $last, total:\n"),
		"[*] --> idle : Start()\n", "' CSDF-HINT-READS total:\n[*] --> idle : Start()\n", 1))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	text, err := coreio.Write(d)
	if err != nil {
		t.Fatal(err)
	}
	got, err := readNextStateFuncs(text)

	// Assert
	if err != nil {
		t.Fatalf("Read(%q): %v", text, err)
	}
	const lines = "' CSDF-HINT-UNCHANGED total\n' CSDF-HINT-COPIES last ← count\n' CSDF-HINT-READS last: $count $last, total:\nbusy --> idle : finish!r ; ; Finish($total, $last, $count)\n"
	if !strings.Contains(text, lines) || !strings.Contains(text, "' CSDF-HINT-READS total:\n[*] --> idle : Start()\n") {
		t.Errorf("Write = %q, want the hint lines before their edges", text)
	}
	if diff := cmp.Diff(d.InitPost, got.InitPost); diff != "" {
		t.Errorf("the start post (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(d.Edges[0].Post, got.Edges[0].Post); diff != "" {
		t.Errorf("the post (-want +got):\n%s", diff)
	}
}

func TestWriteRecordsThePostModeLast(t *testing.T) {
	step := clause.And{Conjuncts: []clause.Formula{clause.Apply{
		Post: clause.Atom{Parts: []clause.Part{clause.Text("Step("), clause.Hole{Term: clause.Free{Name: "n"}}, clause.Text(")")}},
		Out:  []clause.Output{{Var: clause.Free{Name: "n", Primed: true}, Key: "n"}},
	}}}
	cases := map[string]struct {
		mode core.PostMode
		post clause.And
		want string
	}{
		"a diagram recording predicate": {mode: core.PostModePredicate, want: "' CSDF-POST-MODE predicate\n@enduml\n"},
		"a diagram of next-state functions, each written as its atom": {mode: core.PostModeNextStateFunc, post: step,
			want: "@startuml\nstate \"a\" as a\na : n ; N\n[*] --> a\na --> a : c ; ; Step($n)\n' CSDF-POST-MODE next-state-func\n@enduml\n"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := &core.Diagram{States: []string{"a"}, Vars: map[string][]string{"a": {"n"}}, Types: map[string]types.Type{"n": types.Named("N")}, Init: "a", PostMode: c.mode,
				Edges: []core.Edge{{Src: "a", Dst: "a", Event: core.Event{Channel: "c"}, Post: c.post}}}

			// Execute
			text, err := coreio.Write(d)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if !strings.HasSuffix(text, c.want) {
				t.Errorf("Write = %q, want it to end with %q", text, c.want)
			}
		})
	}
}

func TestWriteRecordsTheLanguage(t *testing.T) {
	// Setup
	d := &core.Diagram{PostMode: core.PostModePredicate, States: []string{"a"}, Vars: map[string][]string{}, Init: "a", Language: &core.Language{Name: "python", Version: "1"}}

	// Execute
	text, err := coreio.Write(d)
	if err != nil {
		t.Fatal(err)
	}
	got, err := step2test.Read("test.puml", strings.NewReader(text))

	// Assert
	if err != nil {
		t.Fatalf("step2test.Read(%q): %v", text, err)
	}
	if !strings.Contains(text, "@startuml\n' CSDF-LANGUAGE python 1\n") {
		t.Errorf("Write = %q, want the language recorded", text)
	}
	if diff := cmp.Diff(d.Language, got.Language); diff != "" {
		t.Errorf("step2test.Read(Write(d)) language mismatch (-want +got):\n%s", diff)
	}
}

func TestReadRefusesAnInputFunctionInACSDFRecordingNoPostMode(t *testing.T) {
	// Execute
	tree, err := csdf.ParseStep2("test.puml", strings.NewReader("@startuml\nstate \"A\" as a\na : n ; N\n[*] --> a\na --> a : c?x ; @inputs(Jobs | n | x)\nnote as channels\n  channel c : X\nend note\n@enduml\n"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = coreio.LowerAccepting("test.puml", tree, coreio.NoLift, core.AllPostModes)

	// Assert
	if err == nil || !strings.Contains(err.Error(), "@inputs is written by the tools") {
		t.Errorf("Read: got %v, want the @inputs refused", err)
	}
}

// TestWriteWritesAFamilyOfNoBlockInTheStartState writes a family that no
// state has a block of, as one read from the diagram JSON, which holds
// no blocks: in the start state, read back with it.
func TestWriteWritesAFamilyOfNoBlockInTheStartState(t *testing.T) {
	// Setup
	d := &core.Diagram{PostMode: core.PostModePredicate,
		States: []string{"a", "b"}, Vars: map[string][]string{"b": {"xs"}}, Init: "a",
		Types:    map[string]types.Type{"xs": types.MapOf(types.Named("K"), types.Named("V"))},
		Families: []core.FamilyStates{{Map: "xs", Key: "k", KeyType: types.Named("K"), Init: "n", States: []string{"n"}, Vars: map[string][]string{}}},
	}

	// Execute
	text, err := coreio.Write(d)
	if err != nil {
		t.Fatal(err)
	}
	got, err := step2test.Read("test.puml", strings.NewReader(text))

	// Assert
	if err != nil {
		t.Fatalf("%v in\n%s", err, text)
	}
	if len(got.Families) != 1 || got.Families[0].Map != "xs" || got.Families[0].Blocks["a"] == "" {
		t.Errorf("read back the families %+v of\n%s", got.Families, text)
	}
}
