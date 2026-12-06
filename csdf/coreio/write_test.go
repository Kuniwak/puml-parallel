package coreio_test

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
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
			d: &core.Diagram{
				States: []string{"a", "b"},
				Vars:   map[string][]string{},
				Init:   "a",
				Edges:  []core.Edge{{Src: "a", Dst: "b", Event: core.Event{Channel: "e"}}},
				Ends:   []core.End{{Src: "a"}, {Src: "b"}},
			},
			want: `@startuml
state "a" as a
state "b" as b
[*] --> a
a --> b : e
a --> [*]
b --> [*]
@enduml
`,
		},
		{
			name: "observations",
			d: &core.Diagram{
				States:   []string{"n", "a", "b"},
				Vars:     map[string][]string{"a": {"x"}, "b": {"x", "y"}},
				Types:    map[string]types.Type{"x": types.Named("N"), "y": types.Named("N")},
				Init:     "n",
				Edges:    []core.Edge{{Src: "n", Dst: "a", Event: core.Event{Channel: "make"}, Post: mustParse(t, "$x' = 0")}},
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
@enduml
`,
		},
		{
			name: "a family, written in the state its block is in",
			d: &core.Diagram{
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
@enduml
`,
		},
		{
			name: "a view of no state",
			d: &core.Diagram{
				States:   []string{"a"},
				Vars:     map[string][]string{},
				Init:     "a",
				Observes: &core.Observation{Observables: []core.Observable{{Name: "v", States: []string{}}}},
			},
			want: `@startuml
' CSDF-OBSERVE v =
state "a" as a
[*] --> a
@enduml
`,
		},
		{
			name: "states, variables, the start edge and edges",
			d: &core.Diagram{
				States:   []string{"s"},
				Vars:     map[string][]string{"s": {"x"}},
				Types:    map[string]types.Type{"x": types.Named("N")},
				Channels: map[string][]types.Type{"inc": {types.Named("N")}},
				Init:     "s",
				InitPost: mustParse(t, "$x' = 0"),
				Edges: []core.Edge{
					{Src: "s", Dst: "s", Event: core.Event{Channel: "inc", Fields: []core.Field{{Send: true, Name: "x"}}},
						Guard: mustParse(t, "$x < 1"), Post: mustParse(t, "$x' = $x + 1")},
					{Src: "s", Dst: "s", Event: core.Event{Channel: "reset"}, Post: mustParse(t, "$x' = 0")},
					{Src: "s", Dst: "s", Event: core.Event{Channel: "look"}, Guard: mustParse(t, "$x ; は 0")},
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
@enduml
`,
		},
		{
			name: "∃, received fields and an end edge",
			d: &core.Diagram{
				States:   []string{"a", "b"},
				Vars:     map[string][]string{},
				Channels: map[string][]types.Type{"put": {types.Named("K")}},
				Init:     "a",
				Edges: []core.Edge{
					{Src: "a", Dst: "b", Event: core.Event{Channel: "put", Fields: []core.Field{{Name: "k"}}},
						Guard: mustParse(t, "@exists(y : Y) ($y < $k)")},
				},
				Ends: []core.End{{Src: "b", Guard: mustParse(t, "片付いている")}},
			},
			want: `@startuml
state "a" as a
state "b" as b
[*] --> a
a --> b : put?k ; @exists(y : Y) ($y < $k)
b --> [*] : 片付いている
note as channels
  channel put : K
end note
@enduml
`,
		},
		{
			name: "an assume note",
			d: &core.Diagram{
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
@enduml
`,
		},
		{
			name: "a title and states labelled apart from their IDs",
			d: &core.Diagram{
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
@enduml
`,
		},
		{
			name: "declared types and channels",
			d: &core.Diagram{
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
@enduml
`,
		},
		{
			name: "states in an order of their own",
			d: &core.Diagram{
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
			if diff := cmp.Diff(c.want, got, cmpopts.IgnoreFields(core.Edge{}, "Line"), cmpopts.IgnoreFields(core.Diagram{}, "InitLine")); diff != "" {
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
			got, err := step2test.Read(text)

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

func TestWriteRefuses(t *testing.T) {
	cases := []struct {
		name string
		d    *core.Diagram
		want string
	}{
		{
			name: "the post mode next-state-func, which the writer does not write yet",
			d:    &core.Diagram{States: []string{"a"}, Init: "a", PostMode: core.PostModeNextStateFunc},
			want: "the post mode next-state-func is not supported yet",
		},
		{
			name: "a label holding a line break, which a state name cannot write",
			d:    &core.Diagram{States: []string{"a"}, Init: "a", Labels: map[string]string{"a": "x\ny"}},
			want: `the label "x\ny" of the state a holds a control character, which a state name cannot`,
		},
		{
			name: "a family no state has a block of, in a diagram whose start state is none of its states",
			d: &core.Diagram{
				States: []string{"a"}, Init: "z",
				Families: []core.FamilyStates{{Map: "xs", Key: "k", KeyType: types.Named("K"), Init: "n", States: []string{"n"}, Vars: map[string][]string{}}},
			},
			want: `no state has a block of the family xs, and the start state "z" is none of the states to write one in`,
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

// TestWriteWritesALabelWithTheBackslashesPlantUMLReadsEscaped writes a
// backslash as itself, and as a character reference before what PlantUML
// would read with it.
func TestWriteWritesALabelWithTheBackslashesPlantUMLReadsEscaped(t *testing.T) {
	// Setup
	d := &core.Diagram{States: []string{"a"}, Init: "a", Labels: map[string]string{"a": `P \ {a} ✓ τ \t`}}

	// Execute
	text, err := coreio.Write(d)

	// Assert
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if want := `state "P \ {a} ✓ τ &#92;t" as a` + "\n"; !strings.Contains(text, want) {
		t.Errorf("Write = %q, want it to hold %q", text, want)
	}
	back, err := coreio.Read(text)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if got := back.Labels["a"]; got != `P \ {a} ✓ τ \t` {
		t.Errorf("the label read back = %q", got)
	}
}

// TestReadOfWriteKeepsALabelThatHoldsMarkup writes a label that would be
// markup of Creole escaped, so that PlantUML draws it, and Read reads it, as
// written.
func TestReadOfWriteKeepsALabelThatHoldsMarkup(t *testing.T) {
	// Setup
	label := `* say "hi" P[[a <- b]] __x__ a\nb \~`
	d := &core.Diagram{States: []string{"a"}, Init: "a", Labels: map[string]string{"a": label}}

	// Execute
	text, err := coreio.Write(d)

	// Assert
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if want := `state "&#42; say &#34;hi&#34; P~[[a <- b]] ~__x__ a&#92;nb &#92;~" as a` + "\n"; !strings.Contains(text, want) {
		t.Errorf("Write = %q, want it to hold %q", text, want)
	}
	back, err := coreio.Read(text)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if got := back.Labels["a"]; got != label {
		t.Errorf("the label read back = %q, want %q", got, label)
	}
}

// TestReadOfWriteKeepsAnEdgeLabelThatHoldsMarkup writes the clauses and
// events that would be markup of Creole escaped, so that PlantUML draws
// them, and Read reads them, as written.
func TestReadOfWriteKeepsAnEdgeLabelThatHoldsMarkup(t *testing.T) {
	// Setup
	d := &core.Diagram{
		States:   []string{"a"},
		Vars:     map[string][]string{"a": {"x"}},
		Types:    map[string]types.Type{"x": types.Named("N")},
		Init:     "a",
		InitPost: mustParse(t, "-$x' = 1"),
		Edges: []core.Edge{{Src: "a", Dst: "a", Event: core.Event{Channel: "b__c__d"},
			Guard: mustParse(t, "f($x ** 2 ** 3)"), Post: mustParse(t, "g($x' // 2 // 3)")}},
		Ends:    []core.End{{Src: "a", Guard: mustParse(t, "*$x")}},
		Assumes: []core.Assumption{{ID: "fair", Text: "x ** 2 ** 3"}},
	}

	// Execute
	text, err := coreio.Write(d)

	// Assert
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	for _, want := range []string{
		"[*] --> a : &#45;$x' = 1\n",
		"a --> a : b~__c__d ; f($x ~** 2 ** 3) ; g($x' ~// 2 // 3)\n",
		"a --> [*] : &#42;$x\n",
		"  assume x ~** 2 ** 3\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("Write = %q, want it to hold %q", text, want)
		}
	}
	back, err := step2test.Read(text)
	if err != nil {
		t.Fatalf("Read: %v\n%s", err, text)
	}
	if diff := cmp.Diff(d, back, sameClauses, cmpopts.IgnoreFields(core.Edge{}, "Line"), cmpopts.IgnoreFields(core.Diagram{}, "InitLine"), cmpopts.EquateEmpty()); diff != "" {
		t.Errorf("Read of Write (-want +got):\n%s", diff)
	}
}

// TestReadOfWriteKeepsTheBackslashesOfAClause writes the backslashes of a
// clause, its escaped ; and backslash among them, so that PlantUML draws
// them, and Read reads them, as the clause holds them.
func TestReadOfWriteKeepsTheBackslashesOfAClause(t *testing.T) {
	// Setup
	d := &core.Diagram{
		States: []string{"a"},
		Vars:   map[string][]string{"a": {"x"}},
		Types:  map[string]types.Type{"x": types.Named("N")},
		Init:   "a",
		Edges: []core.Edge{{Src: "a", Dst: "a", Event: core.Event{Channel: "e"},
			Guard: mustParse(t, `g(a\;b, $x)`), Post: mustParse(t, `h(c\\, \t, $x')`)}},
	}

	// Execute
	text, err := coreio.Write(d)

	// Assert
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if want := `a --> a : e ; g(a\;b, $x) ; h(c\, &#92;t, $x')` + "\n"; !strings.Contains(text, want) {
		t.Errorf("Write = %q, want it to hold %q", text, want)
	}
	back, err := step2test.Read(text)
	if err != nil {
		t.Fatalf("Read: %v\n%s", err, text)
	}
	if diff := cmp.Diff(d, back, sameClauses, cmpopts.IgnoreFields(core.Edge{}, "Line"), cmpopts.IgnoreFields(core.Diagram{}, "InitLine"), cmpopts.EquateEmpty()); diff != "" {
		t.Errorf("Read of Write (-want +got):\n%s", diff)
	}
}

// TestReadOfWriteKeepsAStateVariableThatHoldsMarkup writes a state
// variable and its type escaped whole, so that PlantUML draws them, and
// Read reads them, as written.
func TestReadOfWriteKeepsAStateVariableThatHoldsMarkup(t *testing.T) {
	// Setup
	d := &core.Diagram{
		States: []string{"a"},
		Vars:   map[string][]string{"a": {"b__c"}},
		Types:  map[string]types.Type{"b__c": types.Named("D__E")},
		Init:   "a",
	}

	// Execute
	text, err := coreio.Write(d)

	// Assert
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if want := "a : b~__c ; D__E\n"; !strings.Contains(text, want) {
		t.Errorf("Write = %q, want it to hold %q", text, want)
	}
	back, err := step2test.Read(text)
	if err != nil {
		t.Fatalf("Read: %v\n%s", err, text)
	}
	if diff := cmp.Diff(d, back, cmpopts.IgnoreFields(core.Diagram{}, "InitLine"), cmpopts.EquateEmpty()); diff != "" {
		t.Errorf("Read of Write (-want +got):\n%s", diff)
	}
}

// TestWriteEscapesMarkupAcrossThePartsOfALabel writes a marker that would
// close in another part of the label escaped, as PlantUML draws the line
// whole.
func TestWriteEscapesMarkupAcrossThePartsOfALabel(t *testing.T) {
	// Setup
	d := &core.Diagram{
		States: []string{"a"},
		Vars:   map[string][]string{"a": {"x"}},
		Types:  map[string]types.Type{"x": types.Named("N")},
		Init:   "a",
		Edges: []core.Edge{{Src: "a", Dst: "a", Event: core.Event{Channel: "b__c"},
			Guard: mustParse(t, "f(d__e)")}},
	}

	// Execute
	text, err := coreio.Write(d)

	// Assert
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if _, err := step2test.Read(text); err != nil {
		t.Errorf("Read: %v\n%s", err, text)
	}
}

func TestReadOfWriteKeepsAnInputFunction(t *testing.T) {
	// Setup
	d := &core.Diagram{States: []string{"a"}, Vars: map[string][]string{"a": {"n"}}, Init: "a",
		Edges: []core.Edge{{Src: "a", Dst: "a", Event: core.Event{Channel: "c", Fields: []core.Field{{Name: "x"}}},
			Guard: clause.And{Conjuncts: []clause.Formula{clause.Builtin{Op: clause.OpInputs, Function: "Jobs", Inputs: 1, Args: []clause.Term{clause.Free{Name: "n"}, clause.Free{Name: "x"}}}}}}},
		Channels: map[string][]types.Type{"c": {types.Named("X")}}, Types: map[string]types.Type{"n": types.Named("N")}}

	// Execute
	text, err := coreio.Write(d)
	if err != nil {
		t.Fatal(err)
	}
	got, err := step2test.Read(text)

	// Assert
	if err != nil {
		t.Fatalf("step2test.Read(%q): %v", text, err)
	}
	if !strings.Contains(text, "@startuml\n' CSDF-POST-MODE predicate\n") || !strings.Contains(text, "a --> a : c?x ; @inputs(Jobs | n | x)") {
		t.Errorf("Write = %q, want the @inputs in the guard", text)
	}
	if diff := cmp.Diff(d.Edges[0].Guard, got.Edges[0].Guard); diff != "" {
		t.Errorf("step2test.Read(Write(d)) guard mismatch (-want +got):\n%s", diff)
	}
}

func TestWriteRecordsTheLanguage(t *testing.T) {
	// Setup
	d := &core.Diagram{States: []string{"a"}, Vars: map[string][]string{}, Init: "a", Language: &core.Language{Name: "python", Version: "1"}}

	// Execute
	text, err := coreio.Write(d)
	if err != nil {
		t.Fatal(err)
	}
	got, err := step2test.Read(text)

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
	_, err := step2test.Read("@startuml\nstate \"A\" as a\na : n\n[*] --> a\na --> a : c?x ; @inputs(Jobs | n | x)\nnote as channels\n  channel c : X\nend note\n@enduml\n")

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
	d := &core.Diagram{
		States: []string{"a", "b"}, Vars: map[string][]string{"b": {"xs"}}, Init: "a",
		Types:    map[string]types.Type{"xs": types.MapOf(types.Named("K"), types.Named("V"))},
		Families: []core.FamilyStates{{Map: "xs", Key: "k", KeyType: types.Named("K"), Init: "n", States: []string{"n"}, Vars: map[string][]string{}}},
	}

	// Execute
	text, err := coreio.Write(d)
	if err != nil {
		t.Fatal(err)
	}
	got, err := step2test.Read(text)

	// Assert
	if err != nil {
		t.Fatalf("%v in\n%s", err, text)
	}
	if len(got.Families) != 1 || got.Families[0].Map != "xs" || got.Families[0].Blocks["a"] == "" {
		t.Errorf("read back the families %+v of\n%s", got.Families, text)
	}
}
