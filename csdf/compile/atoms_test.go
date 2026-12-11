package compile

import (
	"errors"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/inprocess"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc/messages"
)

func guard(text ...string) clause.AtomWire {
	w := clause.AtomWire{Text: text}
	for i := range text[1:] {
		w.Holes = append(w.Holes, i)
		w.Primed = append(w.Primed, false)
	}
	return w
}

// post is the atom of text whose holes read the arguments in order, those
// primed after the step.
func post(primed []bool, text ...string) clause.AtomWire {
	w := clause.AtomWire{Text: text, Primed: primed}
	for i := range text[1:] {
		w.Holes = append(w.Holes, i)
	}
	return w
}

func TestGenerateAtomsWritesGoOfEachAtomAtItsSourceLine(t *testing.T) {
	// Setup
	atoms := []Atom{
		{Wire: guard("Lt(", ", Int(2))"), File: "d.puml", Line: 3},
		{Wire: post([]bool{true, false}, "Eq(", ", Add(", ", Int(1)))"), File: "d.puml", Line: 4},
		{Wire: post([]bool{true, true, false}, "In(Tup(", ", ", "), ", ")"), File: "d.puml", Line: 5},
	}

	// Execute
	got, err := GenerateAtoms(atoms, nil)

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	src := got.Source
	if _, err := parser.ParseFile(token.NewFileSet(), "atoms.go", src, parser.AllErrors); err != nil {
		t.Fatalf("not Go: %v\n%s", err, src)
	}
	for _, want := range []string{
		"//line d.puml:3\n\treturn Lt(_0, Int(2))",
		"//line d.puml:4\n\treturn Add(_1, Int(1))",
		"//line d.puml:5\n\treturn _2",
		"inprocess.Allowed(csdfAtom1(before[0]), false, nil)",
		"inprocess.Allowed(csdfAtom2(before[0]), true, []int{0, 1})",
	} {
		if !strings.Contains(string(src), want) {
			t.Errorf("want %q in\n%s", want, src)
		}
	}
	wantGuards := map[string]string{inprocess.Key(atoms[0].Wire): "CsdfGuard0"}
	wantPosts := map[string]string{inprocess.Key(atoms[1].Wire): "CsdfPost1", inprocess.Key(atoms[2].Wire): "CsdfPost2"}
	if diff := cmp.Diff(wantGuards, got.Guards); diff != "" {
		t.Errorf("Guards (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(wantPosts, got.Posts); diff != "" {
		t.Errorf("Posts (-want +got):\n%s", diff)
	}
}

func TestGenerateAtomsWritesTheLeavesOfEachGuardAsTheGoGlueSplitsItEachEvaluatedOnlyWhereTheGuardWould(t *testing.T) {
	tests := map[string]struct {
		atom clause.AtomWire
		want string
	}{
		"one condition, one leaf": {atom: guard("Lt(", ", Int(2))"), want: "return leaf(0, Lt(_0, Int(2))), out"},
		"or, and and not, each leaf in order, short-circuited as Go is": {atom: guard("Eq(", ", Int(1)) || !(Gt(", ", Int(0)) && Ok(", "))"),
			want: "return (leaf(0, Eq(_0, Int(1))) || !((leaf(1, Gt(_1, Int(0))) && leaf(2, Ok(_2))))), out"},
		"a membership of literals, a leaf per literal": {atom: guard("In(", ", Tup(Int(1), Int(5)))"),
			want: "return (leaf(0, Eq(_0, Int(1))) || leaf(1, Eq(_0, Int(5)))), out"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			atoms := []Atom{{Wire: tc.atom, File: "d.puml", Line: 3}}

			// Execute
			got, err := GenerateAtoms(atoms, nil)

			// Verify
			if err != nil {
				t.Fatal(err)
			}
			if _, err := parser.ParseFile(token.NewFileSet(), "atoms.go", got.Source, parser.AllErrors); err != nil {
				t.Fatalf("not Go: %v\n%s", err, got.Source)
			}
			for _, want := range []string{
				"leaf := func(k int, v bool) bool {\n\t\tout[k] = &v\n\t\treturn v\n\t}\n",
				"//line d.puml:3\n\t" + tc.want,
				"func CsdfLeaves0(args []*value.Value) (held bool, leaves []*bool, err error) {",
			} {
				if !strings.Contains(string(got.Source), want) {
					t.Errorf("want %q in\n%s", want, got.Source)
				}
			}
			if diff := cmp.Diff(map[string]string{inprocess.Key(tc.atom): "CsdfLeaves0"}, got.Leaves); diff != "" {
				t.Errorf("Leaves (-want +got):\n%s", diff)
			}
		})
	}
}

func TestGenerateAtomsWritesANextStateFunctionApartFromAGuardOfItsText(t *testing.T) {
	// Setup
	atoms := []Atom{
		{Wire: guard("Step(", ")"), File: "d.puml", Line: 3},
		{Wire: guard("Step(", ")"), Transform: true, File: "d.puml", Line: 4},
	}

	// Execute
	got, err := GenerateAtoms(atoms, nil)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	src := got.Source
	if _, err := parser.ParseFile(token.NewFileSet(), "atoms.go", src, parser.AllErrors); err != nil {
		t.Fatalf("not Go: %v\n%s", err, src)
	}
	for _, want := range []string{
		"func csdfAtom1(_0 *value.Value) *value.Value {\n//line d.puml:4\n\treturn Step(_0)",
		"func CsdfTransform1(before []*value.Value) (out []map[string]*value.Value, err error) {",
		`defer CatchAll(&err, "d.puml:4: the next-state function Step($_0)")`,
		"return inprocess.Records(csdfAtom1(before[0])), nil",
		`transforms["Step($_0)"] = CsdfTransform1`,
		"Transforms: transforms,",
	} {
		if !strings.Contains(string(src), want) {
			t.Errorf("want %q in\n%s", want, src)
		}
	}
	key := inprocess.Key(atoms[0].Wire)
	if diff := cmp.Diff(map[string]string{key: "CsdfGuard0"}, got.Guards); diff != "" {
		t.Errorf("Guards (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(map[string]string{key: "CsdfTransform1"}, got.Transforms); diff != "" {
		t.Errorf("Transforms (-want +got):\n%s", diff)
	}
}

func TestGenerateAtomsRefusesANextStateFunctionReadingAValueAfterTheStep(t *testing.T) {
	// Execute
	_, err := GenerateAtoms([]Atom{{Wire: post([]bool{true}, "Step(", ")"), Transform: true, File: "d.puml", Line: 7}}, nil)

	// Assert
	var ae *AtomError
	if !errors.As(err, &ae) || ae.Reason != messages.WhyReadsAfterStep {
		t.Errorf("err = %v, want an AtomError saying %q", err, messages.WhyReadsAfterStep)
	}
}

func TestGenerateAtomsCallsEachInputFunctionOfItsInputsAtItsSourceLine(t *testing.T) {
	// Setup
	inputs := []Input{{Function: "Jobs", Inputs: 2, File: "d.puml", Line: 9}, {Function: "Start", File: "d.puml", Line: 12}, {Function: "Promoted", Inputs: 1, File: "d.puml"}}

	// Execute
	got, err := GenerateAtoms(nil, inputs)

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	src := got.Source
	if _, err := parser.ParseFile(token.NewFileSet(), "atoms.go", src, parser.AllErrors); err != nil {
		t.Fatalf("not Go: %v\n%s", err, src)
	}
	for _, want := range []string{
		"func csdfInput0(_0, _1 *value.Value) *value.Value {\n//line d.puml:9\n\treturn Jobs(_0, _1)",
		"func csdfInput1() *value.Value {\n//line d.puml:12\n\treturn Start()",
		"func csdfInput2(_0 *value.Value) *value.Value {\n\treturn Promoted(_0)",
		"func CsdfInputs0(ins []*value.Value) (out [][]*value.Value, err error) {",
		`defer CatchAll(&err, "d.puml:9: the input function Jobs")`,
		"return inprocess.Valuations(csdfInput0(ins[0], ins[1])), nil",
		`inputs["Jobs"] = CsdfInputs0`,
		"Inputs: inputs}",
	} {
		if !strings.Contains(string(src), want) {
			t.Errorf("want %q in\n%s", want, src)
		}
	}
	if diff := cmp.Diff(map[string]string{"Jobs": "CsdfInputs0", "Start": "CsdfInputs1", "Promoted": "CsdfInputs2"}, got.Inputs); diff != "" {
		t.Errorf("Inputs (-want +got):\n%s", diff)
	}
}

func TestGenerateAtomsRefusesWhatIsNoAtomOfTheGlue(t *testing.T) {
	tests := map[string]struct {
		atom clause.AtomWire
		want string
	}{
		"no expression":        {atom: guard("Lt(", ", "), want: "is no Go expression"},
		"a statement":          {atom: guard("", " := 1"), want: "is no Go expression"},
		"a post of no shape":   {atom: post([]bool{true}, "Lt(", ", Int(1))"), want: "Eq($x', e), In($x', e)"},
		"a post reading after": {atom: clause.AtomWire{Text: []string{"Eq(", ", ", ")"}, Holes: []int{0, 0}, Primed: []bool{true}}, want: "Eq($x', e), In($x', e)"},
		"a post missing one":   {atom: post([]bool{true, true}, "Eq(", ", Int(", "))"), want: "Eq($x', e), In($x', e)"},
		"a name of a hole":     {atom: guard("Eq(_0, ", ")"), want: "_N"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := GenerateAtoms([]Atom{{Wire: tc.atom, File: "d.puml", Line: 7}}, nil)
			var ae *AtomError
			if !errors.As(err, &ae) || ae.Line != 7 || !strings.Contains(err.Error(), tc.want) || !strings.HasPrefix(err.Error(), "d.puml:7: ") {
				t.Errorf("err = %v, want an AtomError at d.puml:7 saying %q", err, tc.want)
			}
		})
	}
}

func TestAnAtomDrawnNowhereNamesNoPosition(t *testing.T) {
	tests := map[string]struct {
		atoms  []Atom
		inputs []Input
		want   string
	}{
		"an atom the compiler refuses": {atoms: []Atom{{Wire: guard("Lt(", ", ")}}, want: `the atom "Lt($_0, "`},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := GenerateAtoms(tc.atoms, tc.inputs)

			// Assert
			if err == nil || !strings.HasPrefix(err.Error(), tc.want) {
				t.Errorf("err = %v, want one starting %q, naming no position", err, tc.want)
			}
		})
	}
}

func TestTheCodeOfAnAtomDrawnNowhereHasNoLineDirective(t *testing.T) {
	// Setup
	atoms := []Atom{{Wire: guard("Lt(", ", Int(3))"), Function: "Lt($_0, Int(3))"}}
	inputs := []Input{{Function: "Promoted", Inputs: 1}}

	// Execute
	src, err := GenerateAtoms(atoms, inputs)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(src.Source), ":0") {
		t.Errorf("want no position of line 0 in\n%s", src.Source)
	}
}

func TestAtIsNothingForLineZero(t *testing.T) {
	tests := map[string]struct {
		file string
		line int
		want string
	}{
		"a position":    {file: "d.puml", line: 7, want: "d.puml:7: "},
		"drawn nowhere": {file: "", line: 0, want: ""},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := At(tc.file, tc.line)

			// Assert
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestAnAtomsKeyTellsANextStateFunctionApartFromAGuardOfItsText(t *testing.T) {
	// Setup
	w := guard("Step(", ")")

	// Execute
	asGuard, asFunction, again := Atom{Wire: w}.Key(), Atom{Wire: w, Transform: true}.Key(), Atom{Wire: w, File: "d.puml", Line: 3}.Key()

	// Assert
	if asGuard == asFunction || asGuard != again {
		t.Errorf("keys %q, %q and %q: want the guard's apart from the function's, and where it is written no part of it", asGuard, asFunction, again)
	}
}
