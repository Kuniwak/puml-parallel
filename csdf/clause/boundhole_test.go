package clause_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/google/go-cmp/cmp"
)

// boundHoleCases are the cases of testdata/bound_holes.json, shared with
// csdfbmc/tests/test_bound_holes.py.
type boundHoleCases struct {
	Cut []struct {
		Case   string   `json:"case"`
		Text   string   `json:"text"`
		Pieces []string `json:"pieces"`
		Holes  []int    `json:"holes"`
		Names  []string `json:"names"`
	} `json:"cut"`
	Uncut []struct {
		Case    string   `json:"case"`
		Text    string   `json:"text"`
		Builtin bool     `json:"builtin"`
		Within  []string `json:"within"`
		Want    string   `json:"want"`
		Error   string   `json:"error"`
	} `json:"uncut"`
}

func readBoundHoleCases(t *testing.T) boundHoleCases {
	t.Helper()
	data, err := os.ReadFile("testdata/bound_holes.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases boundHoleCases
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	return cases
}

// candidateOf is the candidate bound hole a name of the shared cases
// stands for, a primed one ending in '.
func candidateOf(name string) clause.Term {
	if base, ok := strings.CutSuffix(name, "'"); ok {
		return clause.Free{Name: "?" + base, Primed: true}
	}
	return clause.BoundHole(name)
}

func TestCutBoundHolesAsTheSharedCasesSay(t *testing.T) {
	for _, tt := range readBoundHoleCases(t).Cut {
		t.Run(tt.Case, func(t *testing.T) {
			// Setup
			w := clause.AtomWire{Text: []string{tt.Text}, Holes: []int{}, Primed: []bool{}}

			// Execute
			got, terms := clause.CutBoundHoles(w, nil, clause.EveryName)

			// Assert
			if d := cmp.Diff(tt.Pieces, got.Text); d != "" {
				t.Errorf("text (-want +got):\n%s", d)
			}
			if d := cmp.Diff(tt.Holes, got.Holes); d != "" {
				t.Errorf("holes (-want +got):\n%s", d)
			}
			var want []clause.Term
			for _, n := range tt.Names {
				want = append(want, candidateOf(n))
			}
			if d := cmp.Diff(want, terms); d != "" {
				t.Errorf("terms (-want +got):\n%s", d)
			}
			for i, b := range got.Bound {
				if !b {
					t.Errorf("argument %d is not marked bound", i)
				}
			}
		})
	}
}

func TestCutBoundHolesCutsAfterTheArgumentsOfDollarHoles(t *testing.T) {
	// Setup
	w := clause.AtomWire{Text: []string{"", " in ?j"}, Holes: []int{0}, Primed: []bool{false}}

	// Execute
	got, terms := clause.CutBoundHoles(w, []clause.Term{clause.Free{Name: "m"}}, clause.EveryName)

	// Assert
	if d := cmp.Diff([]string{"", " in ", ""}, got.Text); d != "" {
		t.Errorf("text (-want +got):\n%s", d)
	}
	if d := cmp.Diff([]int{0, 1}, got.Holes); d != "" {
		t.Errorf("holes (-want +got):\n%s", d)
	}
	if d := cmp.Diff([]clause.Term{clause.Free{Name: "m"}, clause.BoundHole("j")}, terms); d != "" {
		t.Errorf("terms (-want +got):\n%s", d)
	}
	if d := cmp.Diff([]bool{false, true}, got.Bound); d != "" {
		t.Errorf("bound (-want +got):\n%s", d)
	}
}

func TestCutBoundHolesLeavesANameItIsNotToCutAsText(t *testing.T) {
	// Setup
	w := clause.AtomWire{Text: []string{"?j == ?k'"}, Holes: []int{}, Primed: []bool{}}

	// Execute
	got, terms := clause.CutBoundHoles(w, nil, func(name string) bool { return name == "j" })

	// Assert
	if d := cmp.Diff([]string{"", " == ?k'"}, got.Text); d != "" {
		t.Errorf("text (-want +got):\n%s", d)
	}
	if d := cmp.Diff([]clause.Term{clause.BoundHole("j")}, terms); d != "" {
		t.Errorf("terms (-want +got):\n%s", d)
	}
}

func TestUncutBoundHolesAsTheSharedCasesSay(t *testing.T) {
	for _, tt := range readBoundHoleCases(t).Uncut {
		t.Run(tt.Case, func(t *testing.T) {
			// Setup
			w, terms := clause.CutBoundHoles(clause.AtomWire{Text: []string{tt.Text}, Holes: []int{}, Primed: []bool{}}, nil, clause.EveryName)
			var f clause.Formula
			if tt.Builtin {
				f = clause.Builtin{Op: clause.OpEq, Args: []clause.Term{clause.Free{Name: "n"}, terms[0]}}
			} else {
				var parts []clause.Part
				for i, piece := range w.Text {
					if i > 0 {
						parts = append(parts, clause.Hole{Term: terms[w.Holes[i-1]]})
					}
					if piece != "" {
						parts = append(parts, clause.Text(piece))
					}
				}
				f = clause.Atom{Parts: parts}
			}
			for i := len(tt.Within) - 1; i >= 0; i-- {
				f = clause.Exists{Hint: tt.Within[i], Type: "N", Body: clause.And{Conjuncts: []clause.Formula{f}}}
			}

			// Execute
			got, err := clause.UncutBoundHoles(clause.And{Conjuncts: []clause.Formula{f}})

			// Assert
			if tt.Error != "" {
				if err == nil || !strings.Contains(err.Error(), tt.Error) {
					t.Errorf("got %v, want an error saying %q", err, tt.Error)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			inner := got.Conjuncts[0]
			for range tt.Within {
				inner = inner.(clause.Exists).Body.Conjuncts[0]
			}
			want := clause.Atom{Parts: []clause.Part{clause.Text(tt.Want)}}
			if d := cmp.Diff(want, inner); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}
