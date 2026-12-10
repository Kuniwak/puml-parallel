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
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
)

// conformanceCase is the directory of the case name of the conformance
// suite.
func conformanceCase(name string) string { return "../bmc/conformance/testdata/" + name }

// caseDiagram is the diagram of the conformance case name, its markers
// lifted, and its atoms written by GenerateAtoms.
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
	generated, err := GenerateAtoms(atoms, nil)
	if err != nil {
		t.Fatal(err)
	}
	return d, generated
}

// written is the diagram d written as code, a file of Go that parses.
func written(t *testing.T, d *core.Diagram, atoms GeneratedAtoms, environment ...string) transitionsCode {
	t.Helper()
	code, err := writeTransitions(d, glue.Checks{}, atoms, environment)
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
		"a function of the environment asked": {diagram: "environment", environment: []string{"Allowed($_0)"}, want: []string{
			`if ok, err := c.Decide("Allowed($_0)", fields[0]); err != nil {`,
		}},
		"the leaves of each conjunct of each guard, an atom's by its leaves, another's one": {diagram: "ending", usesDefs: true, want: []string{
			"func guard0(c emitted.Calls, vars, fields []*value.Value) ([][]bool, error) {",
			"leaves0, err := defs.CsdfLeaves0([]*value.Value{vars[0]})",
			"out = append(out, leaves0)",
			"func guard1(c emitted.Calls, vars, fields []*value.Value) ([][]bool, error) {",
			"out = append(out, []bool{value.Equal(vars[0], value.Int(2))})",
			"Step: edge0, Guard: guard0,",
		}},
		"a function of the environment one leaf": {diagram: "environment", environment: []string{"Allowed($_0)"}, want: []string{
			`leaf0, err := c.Decide("Allowed($_0)", fields[0])`,
			"out = append(out, []bool{leaf0})",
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
	tests := map[string]struct {
		change func(d *core.Diagram)
		want   ShapeError
	}{
		"posts read as next-state functions": {func(d *core.Diagram) { d.PostMode = core.PostModeNextStateFunc },
			ShapeError{Where: "the diagram", Shape: "a post read as a next-state function (CSDF-POST-MODE next-state-func)", Awaits: awaitsApply}},
		"independence for --por": {func(d *core.Diagram) {
			d.Annotations = map[string]json.RawMessage{"csdfirpor": json.RawMessage(`{"independent": {"m": {"counting": {"0": "k"}}}}`)}
		}, ShapeError{Where: "the diagram", Shape: "the independence of instances --por reduces by (csdfirpor)"}},
		"promotion": {func(d *core.Diagram) { d.Families = []core.FamilyStates{{Map: "m"}} },
			ShapeError{Where: "the diagram", Shape: "promotion (a family of instances in a map)"}},
		"@inputs": {func(d *core.Diagram) { d.Edges[0].Guard = and(clause.Builtin{Op: clause.OpInputs, Function: "F"}) },
			ShapeError{Where: "the edge 0", Drawn: drawn(15), Shape: "@inputs, an input function", Awaits: awaitsApply}},
		"@apply": {func(d *core.Diagram) { d.Edges[0].Post = and(clause.Apply{}) },
			ShapeError{Where: "the edge 0", Drawn: drawn(15), Shape: "@apply, a next-state function", Awaits: awaitsApply}},
		"∃": {func(d *core.Diagram) { d.InitPost = and(clause.Exists{Type: "Count", Body: and()}) },
			ShapeError{Where: "the start edge", Drawn: drawn(12), Shape: "∃"}},
		"@frame": {func(d *core.Diagram) { d.Edges[1].Guard = and(clause.Builtin{Op: clause.OpFrame}) },
			ShapeError{Where: "the edge 1", Drawn: drawn(16), Shape: "@frame"}},
		"an entry of a map": {func(d *core.Diagram) {
			d.Edges[1].Guard = and(clause.Builtin{Op: clause.OpEq, Args: []clause.Term{clause.Index{Map: n, Key: n}, n}})
		}, ShapeError{Where: "the edge 1", Drawn: drawn(16), Shape: "the entry of a map, m[k]"}},
		"edges of one channel out of one state receiving other fields": {func(d *core.Diagram) {
			d.Channels = map[string][]types.Type{"inc": {d.Types["n"]}}
			d.Edges[0].Event.Fields = []core.Field{{Name: "x"}}
			d.Edges[1].Event = core.Event{Channel: "inc"}
		}, ShapeError{Where: "the edge 1", Drawn: drawn(16), Shape: "an edge of the channel inc out of counting receiving other fields than another"}},
		"a guard reading a value after the step": {func(d *core.Diagram) {
			d.Edges[1].Guard = and(clause.Builtin{Op: clause.OpEq, Args: []clause.Term{clause.Free{Name: "n", Primed: true}, n}})
		}, ShapeError{Where: "the edge 1", Drawn: drawn(16), Shape: "a guard reading a value after the step"}},
		"a sent field of no variable": {func(d *core.Diagram) { d.Edges[1].Event.Fields = []core.Field{{Name: "x", Send: true}} },
			ShapeError{Where: "the edge 1", Drawn: drawn(16), Shape: "the sent field x, which names no variable of counting"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			d, atoms := caseDiagram(t, "ending")
			tc.change(d)

			// Execute
			_, err := writeTransitions(d, glue.Checks{}, atoms, nil)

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
			_, err := writeTransitions(d, glue.Checks{}, atoms, nil)

			// Verify
			if err == nil || err.Error() != tc.want {
				t.Errorf("writeTransitions error = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestShapeErrorNamesWhereTheShapeIsAndWhatItAwaits(t *testing.T) {
	// Setup
	err := &ShapeError{Where: "the edge 0", Drawn: core.DrawnAt("d.puml", 12), Shape: "@inputs, an input function", Awaits: awaitsApply}

	// Execute
	got := err.Error()

	// Verify
	want := "the edge 0 (d.puml:L12): @inputs, an input function is of a shape the transitions written as code do not take yet; it is written of the IR of #531 (post_mode and @apply)"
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
