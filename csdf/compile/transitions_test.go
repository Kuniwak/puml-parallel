package compile

import (
	"bytes"
	"encoding/json"
	"errors"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
)

// conformanceCase is the directory of the case name of the conformance
// suite.
func conformanceCase(name string) string { return "../bmc/conformance/testdata/" + name }

// caseDiagram is the diagram of the conformance case name, its markers
// lifted, and its atoms and input functions written by GenerateAtoms.
func caseDiagram(t *testing.T, name string) (*core.Diagram, GeneratedAtoms) {
	t.Helper()
	raw, err := os.ReadFile(conformanceCase(name) + "/diagram.json")
	if err != nil {
		t.Fatal(err)
	}
	d, err := gomarkers.Diagram(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	atoms, err := AtomsOf(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	inputs, err := InputsOf(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	generated, err := GenerateAtoms(atoms, inputs)
	if err != nil {
		t.Fatal(err)
	}
	return d, generated
}

// written is the diagram d written as code, a file of Go that parses.
func written(t *testing.T, d *core.Diagram, atoms GeneratedAtoms, environment ...string) transitionsCode {
	t.Helper()
	code, err := writeTransitions(d, protocol.Checks{}, atoms, environment)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), ModelFile, "package csdfmodel\n"+string(code.source), parser.AllErrors); err != nil {
		t.Fatalf("not Go: %v\n%s", err, code.source)
	}
	return code
}

func TestWriteTransitionsWritesEachEdgeAsAStep(t *testing.T) {
	n, nAfter := clause.Free{Name: "n"}, clause.Free{Name: "n", Primed: true}
	tests := map[string]struct {
		diagram     string
		environment []string
		change      func(d *core.Diagram)
		want        []string
		usesDefs    bool
	}{
		"the start edge and each edge": {diagram: "ending", usesDefs: true, want: []string{
			"func initial(c emitted.Calls, vars, fields []*value.Value, chosen [][]*value.Value) ([][]*value.Value, error) {",
			"after := []*value.Value{value.Int(0)}",
			"func edge0(",
			"if ok, err := defs.CsdfGuard0([]*value.Value{vars[0]}); err != nil {",
			"tuples0, err := defs.CsdfPost1([]*value.Value{vars[0]})",
			"after := []*value.Value{tuple0[0]}",
			"func edge1(",
			"if !(value.Equal(vars[0], value.Int(2))) {",
			"after := []*value.Value{vars[0]}",
			`Ends: []string{"counted"}`,
			"c.Conjunct()\n\tif ok, err := defs.CsdfGuard0(",
			"c.Held()\n\tvar out [][]*value.Value",
			"c.Checked()",
			`Label: model.Edge{Channel: "inc", Fields: nil, SelfLoop: true,`,
		}},
		"a variable no post gives left to choice": {diagram: "ending", change: func(d *core.Diagram) { d.Edges[1].Post = clause.And{} }, usesDefs: true, want: []string{
			`Chosen: []model.Typed{{Name: "n", Type: "Count"}}, Step: edge1`,
			"for _, choice := range chosen {\n\t\tafter := []*value.Value{choice[0]}",
		}},
		"a post's conjunct of a variable another gave tested": {diagram: "ending", change: func(d *core.Diagram) {
			d.Edges[1].Post = and(
				clause.Builtin{Op: clause.OpEq, Args: []clause.Term{nAfter, n}},
				clause.Builtin{Op: clause.OpNe, Args: []clause.Term{nAfter, clause.Lit{Text: "0"}}})
		}, usesDefs: true, want: []string{"if !(!value.Equal(after[0], value.Int(0))) {\n\t\t\tcontinue\n\t\t}"}},
		"a post's atom joined on a value another gave": {diagram: "overlap", usesDefs: true, want: []string{
			"if !value.Equal(tuple1[0], tuple0[0]) {",
			"after := []*value.Value{tuple0[0], tuple1[1]}",
		}},
		"an input function giving the inputter and tested by the guard": {diagram: "lanes", usesDefs: true, want: []string{
			"if ok, err := c.Gives(defs.CsdfInputs0, []*value.Value{vars[0], vars[1]}, []*value.Value{fields[0], fields[2]}); err != nil {",
			"func edge0Inputs0(c emitted.Calls, vars, fields []*value.Value) ([][]*value.Value, error) {\n\treturn c.Valuations(defs.CsdfInputs0, []*value.Value{vars[0], vars[1]})\n}",
			"Given: []emitted.Given{{Fields: []int{0, 2}, Valuations: edge0Inputs0}}, Step: edge0,",
		}},
		"promotion: a guard reading an entry, an instance put by @frame and @at, what the definitions see": {diagram: "candidates", usesDefs: true, want: []string{
			"entry0, ok, err := builtins.Lookup(vars[0], fields[0])",
			"if ok, err := builtins.At(entry0, \"full\"); err != nil {",
			"frame0, err := builtins.Frame(vars[0], []*value.Value{fields[0]}, []*value.Value{value.Rec(\"empty\", value.Map())})",
			"after := []*value.Value{frame0, vars[1]}",
			"if ok, err := builtins.NotIn(fields[0], vars[1]); err != nil {",
			"defs.CsdfGuard0(c.Seen([]*value.Value{vars[1]}))",
			"[]*value.Value{nil}",
			`Seen: map[string]value.Seen{"empty": {Fields: nil, At: []string{"empty"}`,
		}},
		"the independence of instances --por reduces by": {diagram: "por", want: []string{
			`Independent: core.Independence{"running": {"lamps": {0: "l", 1: "l", 2: "l"}}},`,
		}},
		"the symmetry --symmetry renames by": {diagram: "symmetry", change: func(d *core.Diagram) {
			d.Annotations = map[string]json.RawMessage{"csdfirbmcshrink": json.RawMessage(`{"symmetry":{"groups":[["l0","l1","l2"]],"names":["lamps"],"fields":[],"maps":["lamps"]}}`)}
		}, want: []string{
			`Symmetry: &core.Symmetry{Groups: [][]string{{"l0", "l1", "l2"}}, Names: []string{"lamps"}, Fields: []string{}, Maps: []string{"lamps"}},`,
		}},
		"an instance put at a state holding variables, its field given": {diagram: "candidates", usesDefs: true, change: func(d *core.Diagram) {
			holdingN(d)
			d.Edges[0].Post.Conjuncts = append(d.Edges[0].Post.Conjuncts, clause.Builtin{Op: clause.OpEq, Args: []clause.Term{boxField("n"), clause.Lit{Text: "1"}}})
		}, want: []string{
			"for range chosen {",
			`frame0, err := builtins.Frame(vars[0], []*value.Value{fields[0]}, []*value.Value{value.Rec("empty", value.Map(value.Entry{Key: value.String("n"), Val: value.Int(1)}))})`,
		}},
		"an instance put at a state holding variables, its field chosen": {diagram: "candidates", usesDefs: true, change: holdingN, want: []string{
			"for _, choice := range chosen {",
			`value.Rec("empty", value.Map(value.Entry{Key: value.String("n"), Val: choice[0]}))`,
		}},
		"a function of the environment asked": {diagram: "environment", environment: []string{"Allowed($_0)"}, want: []string{
			`if ok, err := c.Decide("Allowed($_0)", fields[0]); err != nil {`,
		}},
		"the leaves of each conjunct of each guard, an atom's by its leaves, another's one, up to the first false": {diagram: "ending", usesDefs: true, want: []string{
			"func guard0(c emitted.Calls, vars, fields []*value.Value) ([]guardtree.Conjunct, error) {",
			"out := make([]guardtree.Conjunct, 1)",
			"held0, leaves0, err := defs.CsdfLeaves0([]*value.Value{vars[0]})",
			"out[0] = guardtree.EvaluatedOf(leaves0...)",
			"if !held0 {",
			"func guard1(c emitted.Calls, vars, fields []*value.Value) ([]guardtree.Conjunct, error) {",
			"leaf0 := value.Equal(vars[0], value.Int(2))",
			"out[0] = guardtree.EvaluatedOf(&leaf0)",
			"if !leaf0 {",
			"Step: edge0, Guard: guard0,",
		}},
		"the truth structure of each conjunct of each guard, an atom's as the glue answers it, another's one leaf": {diagram: "shortcircuit", usesDefs: true, want: []string{
			"Step: edge0, Guard: guard0, Trees: []guardtree.Tree{guardtree.Or(guardtree.Leaf(), guardtree.Leaf())},",
		}},
		"a builtin's truth structure one leaf": {diagram: "ending", usesDefs: true, want: []string{
			"Step: edge1, Guard: guard1, Trees: []guardtree.Tree{guardtree.Leaf()},",
		}},
		"a function of the environment one leaf": {diagram: "environment", environment: []string{"Allowed($_0)"}, want: []string{
			`leaf0, err := c.Decide("Allowed($_0)", fields[0])`,
			"out[0] = guardtree.EvaluatedOf(&leaf0)",
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			d, atoms := caseDiagram(t, tc.diagram)
			if tc.change != nil {
				tc.change(d)
			}

			// Execute
			code := written(t, d, atoms, tc.environment...)

			// Verify
			for _, want := range tc.want {
				if !strings.Contains(string(code.source), want) {
					t.Errorf("want %q in\n%s", want, code.source)
				}
			}
			if code.usesDefs != tc.usesDefs {
				t.Errorf("usesDefs = %v, want %v", code.usesDefs, tc.usesDefs)
			}
		})
	}
}

func TestWriteTransitionsRefusesAShapeNotWrittenYet(t *testing.T) {
	n := clause.Free{Name: "n"}
	boxes, boxesAfter, b := clause.Free{Name: "boxes"}, clause.Free{Name: "boxes", Primed: true}, clause.Free{Name: "b"}
	at := func(key clause.Term, states ...string) clause.Builtin {
		return clause.Builtin{Op: clause.OpAt, Args: []clause.Term{clause.Index{Map: boxesAfter, Key: key}}, States: states}
	}
	frame := clause.Builtin{Op: clause.OpFrame, Args: []clause.Term{boxesAfter, boxes, b}}
	keep := clause.Builtin{Op: clause.OpEq, Args: []clause.Term{clause.Free{Name: "items", Primed: true}, clause.Free{Name: "items"}}}
	clear := func(d *core.Diagram, cs ...clause.Formula) { d.Edges[0].Post = and(append(cs, keep)...) }
	box := core.DrawnAt("local/BOX.puml", 8)
	tests := map[string]struct {
		diagram string
		change  func(d *core.Diagram)
		want    ShapeError
	}{
		"posts read as next-state functions": {"", func(d *core.Diagram) { d.PostMode = core.PostModeNextStateFunc },
			ShapeError{Where: "the diagram", Shape: "a post read as a next-state function (CSDF-POST-MODE next-state-func)", Awaits: awaitsApply}},
		"@apply": {"", func(d *core.Diagram) { d.Edges[0].Post = and(clause.Apply{}) },
			ShapeError{Where: "the edge 0", Drawn: drawn(15), Shape: "@apply, a next-state function", Awaits: awaitsApply}},
		"∃": {"", func(d *core.Diagram) { d.InitPost = and(clause.Exists{Type: "Count", Body: and()}) },
			ShapeError{Where: "the start edge", Drawn: drawn(12), Shape: "∃"}},
		"@hide": {"", func(d *core.Diagram) { d.Edges[1].Guard = and(clause.Builtin{Op: "hide"}) },
			ShapeError{Where: "the edge 1", Drawn: drawn(16), Shape: "@hide"}},
		"an entry of a map read by a @frame": {"", func(d *core.Diagram) {
			d.Edges[1].Post = and(clause.Builtin{Op: clause.OpFrame, Args: []clause.Term{clause.Free{Name: "n", Primed: true}, clause.Index{Map: n, Key: n}, n}})
		}, ShapeError{Where: "the edge 1", Drawn: drawn(16), Shape: "the entry of a map, m[k], read other than by a test, a value of a post or the inputs of an input function"}},
		"edges of one channel out of one state receiving other fields": {"", func(d *core.Diagram) {
			d.Channels = map[string][]types.Type{"inc": {d.Types["n"]}}
			d.Edges[0].Event.Fields = []core.Field{{Name: "x"}}
			d.Edges[1].Event = core.Event{Channel: "inc"}
		}, ShapeError{Where: "the edge 1", Drawn: drawn(16), Shape: "an edge of the channel inc out of counting receiving other fields than another"}},
		"a guard reading a value after the step": {"", func(d *core.Diagram) {
			d.Edges[1].Guard = and(clause.Builtin{Op: clause.OpEq, Args: []clause.Term{clause.Free{Name: "n", Primed: true}, n}})
		}, ShapeError{Where: "the edge 1", Drawn: drawn(16), Shape: "a guard reading a value after the step"}},
		"two @frame of one map": {"candidates", func(d *core.Diagram) { clear(d, frame, frame, at(b, "empty")) },
			ShapeError{Where: "the edge 0", Drawn: box, Shape: "two @frame of boxes'"}},
		"an instance put at a state twice": {"candidates", func(d *core.Diagram) { clear(d, frame, at(b, "empty"), at(b, "full")) },
			ShapeError{Where: "the edge 0", Drawn: box, Shape: "an instance of boxes' put at a state other than once at each key its @frame opens"}},
		"a key written otherwise than @frame writes it": {"candidates", func(d *core.Diagram) { clear(d, frame, at(clause.Lit{Text: `"b0"`}, "empty")) },
			ShapeError{Where: "the edge 0", Drawn: box, Shape: "an instance of boxes' put at a state other than once at each key its @frame opens"}},
		"an instance put at one of several states": {"candidates", func(d *core.Diagram) { clear(d, frame, at(b, "empty", "full")) },
			ShapeError{Where: "the edge 0", Drawn: box, Shape: "an instance put at one of several states"}},
		"an entry @frame opens left unconstrained": {"candidates", func(d *core.Diagram) { clear(d, frame) },
			ShapeError{Where: "the edge 0", Drawn: box, Shape: "an entry of boxes' its @frame opens, neither put at a state by @at nor removed by @notin"}},
		"a post's atom giving the map of a family": {"", func(d *core.Diagram) { d.Families = []core.FamilyStates{{Map: "n"}} },
			ShapeError{Where: "the edge 0", Drawn: drawn(15), Shape: "a post's atom giving the map of a family"}},
		"the field of a record read by a @frame": {"", func(d *core.Diagram) {
			d.Edges[1].Post = and(clause.Builtin{Op: clause.OpFrame, Args: []clause.Term{clause.Free{Name: "n", Primed: true}, clause.Field{Of: n, Name: "f"}, n}})
		}, ShapeError{Where: "the edge 1", Drawn: drawn(16), Shape: "the field of a record, t.f, read other than by a test, a value of a post or the inputs of an input function"}},
		"a sent field of no variable": {"", func(d *core.Diagram) { d.Edges[1].Event.Fields = []core.Field{{Name: "x", Send: true}} },
			ShapeError{Where: "the edge 1", Drawn: drawn(16), Shape: "the sent field x, which names no variable of counting"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			if tc.diagram == "" {
				tc.diagram = "ending"
			}
			d, atoms := caseDiagram(t, tc.diagram)
			tc.change(d)

			// Execute
			_, err := writeTransitions(d, protocol.Checks{}, atoms, nil)

			// Verify
			var got *ShapeError
			if !errors.As(err, &got) {
				t.Fatalf("writeTransitions error = %v, want %v", err, &tc.want)
			}
			if diff := cmp.Diff(tc.want, *got); diff != "" {
				t.Errorf("ShapeError (-want +got):\n%s", diff)
			}
		})
	}
}

func TestWriteTransitionsRefusesADiagramItCannotWrite(t *testing.T) {
	tests := map[string]struct {
		change func(d *core.Diagram)
		want   string
	}{
		"a clause reading a name of no variable": {func(d *core.Diagram) {
			d.Edges[1].Post = and(clause.Builtin{Op: clause.OpEq, Args: []clause.Term{clause.Free{Name: "n", Primed: true}, clause.Free{Name: "k"}}})
		}, "the edge 1 (" + endingFile + ":L16): it reads k, which is neither a variable of the source nor a field of the event"},
		"a received field of no type": {func(d *core.Diagram) { d.Edges[0].Event.Fields = []core.Field{{Name: "x"}} },
			"the edge 0 (" + endingFile + ":L15): it receives x, of no type of the channel inc"},
		"a variable of no type": {func(d *core.Diagram) { delete(d.Types, "n") },
			"the state counted: the variable n has no type"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			d, atoms := caseDiagram(t, "ending")
			tc.change(d)

			// Execute
			_, err := writeTransitions(d, protocol.Checks{}, atoms, nil)

			// Verify
			if err == nil || err.Error() != tc.want {
				t.Errorf("writeTransitions error = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestShapeErrorNamesWhereTheShapeIsAndWhatItAwaits(t *testing.T) {
	// Setup
	err := &ShapeError{Where: "the edge 0", Drawn: core.DrawnAt("d.puml", 12), Shape: "@apply, a next-state function", Awaits: awaitsApply}

	// Execute
	got := err.Error()

	// Verify
	want := "the edge 0 (d.puml:L12): @apply, a next-state function is of a shape the transitions written as code do not take yet; it is written by S4 of #512 (evaluating apply)"
	if got != want {
		t.Errorf("Error = %q, want %q", got, want)
	}
}

// endingFile is the file the diagram of the conformance case ending was
// drawn in, as its edges' positions name it.
const endingFile = "csdf/bmc/conformance/testdata/ending/diagram.puml"

// drawn are the positions of the line line of endingFile.
func drawn(line int) []core.Position { return core.DrawnAt(endingFile, line) }

func and(cs ...clause.Formula) clause.And { return clause.And{Conjuncts: cs} }

// holdingN is d, of testdata/candidates, with an empty box holding n, an
// integer.
func holdingN(d *core.Diagram) {
	d.Families[0].Vars["empty"] = []string{"n"}
	d.Families[0].Types = map[string]types.Type{"n": types.Named("N")}
}

// boxField is the field name of the box b after the step.
func boxField(name string) clause.Field {
	return clause.Field{Of: clause.Index{Map: clause.Free{Name: "boxes", Primed: true}, Key: clause.Free{Name: "b"}}, Name: name}
}

func TestWriteTransitionsRefusesAnInstanceGivenOtherFieldsThanItsStateHolds(t *testing.T) {
	tests := map[string]struct {
		change func(d *core.Diagram)
		want   string
	}{
		"a field its state does not hold": {func(d *core.Diagram) {
			holdingN(d)
			d.Edges[0].Post.Conjuncts = append(d.Edges[0].Post.Conjuncts, clause.Builtin{Op: clause.OpEq, Args: []clause.Term{boxField("m"), clause.Lit{Text: "1"}}})
		}, "the edge 0 (local/BOX.puml:L8): the post gives boxes'[…].m, but the instance it puts at a state holds only n"},
		"a field of no type": {func(d *core.Diagram) {
			holdingN(d)
			d.Families[0].Types = nil
		}, "the edge 0 (local/BOX.puml:L8): the variable n of an instance of boxes has no type"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			d, atoms := caseDiagram(t, "candidates")
			tc.change(d)

			// Execute
			_, err := writeTransitions(d, protocol.Checks{}, atoms, nil)

			// Assert
			if err == nil || err.Error() != tc.want {
				t.Errorf("writeTransitions error = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestWriteTransitionsRefusesAnInstancePutAtAStateItCannotBeAt(t *testing.T) {
	boxesAfter := clause.Free{Name: "boxes", Primed: true}
	tests := map[string]struct {
		change func(d *core.Diagram)
		want   InstanceStateError
	}{
		"the map of no family": {func(d *core.Diagram) { d.Families = d.Families[1:] },
			InstanceStateError{Where: "the edge 0", Drawn: core.DrawnAt("local/BOX.puml", 8), Map: "boxes", State: "empty", NoFamily: true}},
		"the start state, which is absence": {func(d *core.Diagram) {
			d.Edges[0].Post.Conjuncts[1] = clause.Builtin{Op: clause.OpAt, Args: []clause.Term{clause.Index{Map: boxesAfter, Key: clause.Free{Name: "b"}}}, States: []string{"none"}}
		}, InstanceStateError{Where: "the edge 0", Drawn: core.DrawnAt("local/BOX.puml", 8), Map: "boxes", State: "none"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			d, atoms := caseDiagram(t, "candidates")
			tc.change(d)

			// Execute
			_, err := writeTransitions(d, protocol.Checks{}, atoms, nil)

			// Verify
			var got *InstanceStateError
			if !errors.As(err, &got) {
				t.Fatalf("writeTransitions error = %v, want %v", err, &tc.want)
			}
			if diff := cmp.Diff(tc.want, *got); diff != "" {
				t.Errorf("InstanceStateError (-want +got):\n%s", diff)
			}
		})
	}
}
