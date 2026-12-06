package clause

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestFlatPutsTheConjunctsOfANestedAndInItsPlace(t *testing.T) {
	// Setup
	a := Atom{Parts: []Part{Text("a")}}
	b := Atom{Parts: []Part{Text("b")}}
	c := Atom{Parts: []Part{Text("c")}}

	// Execute
	got := Flat(And{Conjuncts: []Formula{a, And{Conjuncts: []Formula{b, And{Conjuncts: []Formula{c}}}}}})

	// Assert
	if d := cmp.Diff([]Formula{a, b, c}, got); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

func TestMapConjunctsMapsEachConjunctOfFlatInItsPlace(t *testing.T) {
	failed := errors.New("failed")
	b := Atom{Parts: []Part{Text("b")}}
	upper := func(f Formula) (Formula, error) {
		if f.(Atom).Parts[0] == Text("bad") {
			return nil, failed
		}
		return Atom{Parts: []Part{Text(strings.ToUpper(string(f.(Atom).Parts[0].(Text))))}}, nil
	}
	tests := map[string]struct {
		f       And
		want    And
		wantErr error
	}{
		"true": {f: And{}, want: And{}},
		"the conjuncts of a nested and in their place": {
			f:    And{Conjuncts: []Formula{Atom{Parts: []Part{Text("a")}}, And{Conjuncts: []Formula{b}}}},
			want: And{Conjuncts: []Formula{Atom{Parts: []Part{Text("A")}}, Atom{Parts: []Part{Text("B")}}}},
		},
		"a conjunct each fails on": {
			f:       And{Conjuncts: []Formula{b, Atom{Parts: []Part{Text("bad")}}}},
			wantErr: failed,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := MapConjuncts(tt.f, upper)

			// Assert
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if d := cmp.Diff(tt.want, got); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}
