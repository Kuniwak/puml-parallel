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
