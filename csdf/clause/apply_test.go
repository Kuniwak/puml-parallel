package clause

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestMapFormulaRenamesEveryNameOfAnApplyButNeverItsKeys(t *testing.T) {
	// Setup
	f := Apply{
		Post:      atom(Text("Step("), hole(pre("n")), Text(", "), hole(pre("m")), Text(")")),
		Out:       []Output{{Var: post("n"), Key: "n"}, {Var: post("m"), Key: "m"}},
		Unchanged: []Term{pre("m")},
		Copies:    []Copy{{To: pre("n"), From: pre("m")}},
		Reads:     []Read{{Key: "n", Holes: []Term{pre("n")}}, {Key: "m"}},
	}
	renamed := func(v Term, _ int) Term {
		if fv, ok := v.(Free); ok {
			return Free{Name: fv.Name + "_1", Primed: fv.Primed}
		}
		return v
	}

	// Execute
	got := MapFormula(f, 0, renamed)

	// Assert
	want := Apply{
		Post:      atom(Text("Step("), hole(pre("n_1")), Text(", "), hole(pre("m_1")), Text(")")),
		Out:       []Output{{Var: post("n_1"), Key: "n"}, {Var: post("m_1"), Key: "m"}},
		Unchanged: []Term{pre("m_1")},
		Copies:    []Copy{{To: pre("n_1"), From: pre("m_1")}},
		Reads:     []Read{{Key: "n", Holes: []Term{pre("n_1")}}, {Key: "m", Holes: []Term{}}},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("MapFormula mismatch (-want +got):\n%s", diff)
	}
}

func TestNormalizeKeepsAnApplyAsOneConjunctWithItsAtomMergedAndNoEmptyList(t *testing.T) {
	// Setup
	f := And{Conjuncts: []Formula{Apply{
		Post:  atom(Text("Step("), Text(""), hole(pre("n")), Text(")")),
		Out:   []Output{{Var: post("n"), Key: "n"}},
		Reads: []Read{{Key: "n", Holes: []Term{}}},
	}}}

	// Execute
	got := Normalize(f)

	// Assert
	want := And{Conjuncts: []Formula{Apply{
		Post:  atom(Text("Step("), hole(pre("n")), Text(")")),
		Out:   []Output{{Var: post("n"), Key: "n"}},
		Reads: []Read{{Key: "n"}},
	}}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Normalize mismatch (-want +got):\n%s", diff)
	}
}

func TestPrintWritesAnApplyAsItsAtom(t *testing.T) {
	// Setup
	f := Apply{
		Post: atom(Text("Step("), hole(pre("n")), Text(")")),
		Out:  []Output{{Var: post("n"), Key: "n"}},
	}

	// Execute
	got, err := Print(f)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if got != "Step($n)" {
		t.Errorf("Print = %q, want %q", got, "Step($n)")
	}
}

func TestWellFormedRefusesAnApplyThatNoEdgeCouldGive(t *testing.T) {
	step := atom(Text("Step("), hole(pre("n")), Text(")"))
	out := []Output{{Var: post("n"), Key: "n"}}
	cases := map[string]Apply{
		"a primed hole in the post":                         {Post: atom(Text("Step("), hole(post("n")), Text(")")), Out: out},
		"a key bound to no variable":                        {Post: step, Out: []Output{{Var: Lit{Text: "1"}, Key: "n"}}},
		"a key bound twice":                                 {Post: step, Out: []Output{{Var: post("n"), Key: "n"}, {Var: post("m"), Key: "n"}}},
		"an unchanged after the step":                       {Post: step, Out: out, Unchanged: []Term{post("n")}},
		"reads of a key not bound":                          {Post: step, Out: out, Reads: []Read{{Key: "m"}}},
		"a key bound to the entry of a map before the step": {Post: step, Out: []Output{{Var: Field{Of: Index{Map: pre("m"), Key: pre("k")}, Name: "n"}, Key: "n"}}},
	}
	for name, f := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			err := WellFormed(f)

			// Assert
			if err == nil {
				t.Errorf("WellFormed(%#v) = nil, want an error", f)
			}
		})
	}
}

// Promoted, a next-state function returns the variables of an instance,
// each bound to its entry in the map after the step.
func TestWellFormedAcceptsAnApplyBindingAKeyToTheEntryOfAMapAfterTheStep(t *testing.T) {
	// Setup
	f := Apply{Post: atom(Text("Step("), hole(Field{Of: Index{Map: pre("m"), Key: pre("k")}, Name: "n"}), Text(")")),
		Out: []Output{{Var: Field{Of: Index{Map: post("m"), Key: pre("k")}, Name: "n"}, Key: "n"}}}

	// Execute
	err := WellFormed(f)

	// Assert
	if err != nil {
		t.Error(err)
	}
}

func TestEachTermVisitsTheHolesOfAnApplyThenItsOutputsAndHints(t *testing.T) {
	// Setup
	f := Apply{
		Post:      atom(Text("Step("), hole(pre("n")), Text(")")),
		Out:       []Output{{Var: post("n"), Key: "n"}},
		Unchanged: []Term{pre("m")},
		Copies:    []Copy{{To: pre("n"), From: pre("m")}},
		Reads:     []Read{{Key: "n", Holes: []Term{pre("n")}}},
	}

	// Execute
	var got []Term
	EachTerm(f, func(t Term) { got = append(got, t) })

	// Assert
	want := []Term{pre("n"), post("n"), pre("m"), pre("n"), pre("m"), pre("n")}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("EachTerm mismatch (-want +got):\n%s", diff)
	}
}

func TestEachAtomVisitsThePostOfAnApply(t *testing.T) {
	// Setup
	step := atom(Text("Step("), hole(pre("n")), Text(")"))
	f := And{Conjuncts: []Formula{Apply{Post: step, Out: []Output{{Var: post("n"), Key: "n"}}}}}

	// Execute
	var got []Atom
	EachAtom(f, func(a Atom) { got = append(got, a) })

	// Assert
	if diff := cmp.Diff([]Atom{step}, got); diff != "" {
		t.Errorf("EachAtom mismatch (-want +got):\n%s", diff)
	}
}
