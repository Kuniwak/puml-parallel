package compile

import (
	"errors"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v12/csdf/clause"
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
	src, err := GenerateAtoms(atoms, nil)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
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
}

func TestGenerateAtomsCallsEachInputFunctionOfItsInputsAtItsSourceLine(t *testing.T) {
	// Setup
	inputs := []Input{{Function: "Jobs", Inputs: 2, File: "d.puml", Line: 9}, {Function: "Start", File: "d.puml", Line: 12}, {Function: "Promoted", Inputs: 1, File: "d.puml"}}

	// Execute
	src, err := GenerateAtoms(nil, inputs)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "atoms.go", src, parser.AllErrors); err != nil {
		t.Fatalf("not Go: %v\n%s", err, src)
	}
	for _, want := range []string{
		"func csdfInput0(_0, _1 *value.Value) *value.Value {\n//line d.puml:9\n\treturn Jobs(_0, _1)",
		"func csdfInput1() *value.Value {\n//line d.puml:12\n\treturn Start()",
		"func csdfInput2(_0 *value.Value) *value.Value {\n\treturn Promoted(_0)",
		`inputs["Jobs"] = func(ins []*value.Value) (out [][]*value.Value, err error) {`,
		`defer CatchAll(&err, "d.puml:9: the input function Jobs")`,
		"return inprocess.Valuations(csdfInput0(ins[0], ins[1])), nil",
		"Inputs: inputs}",
	} {
		if !strings.Contains(string(src), want) {
			t.Errorf("want %q in\n%s", want, src)
		}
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
