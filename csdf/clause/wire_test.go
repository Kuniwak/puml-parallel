package clause

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestWireOfAnAtom(t *testing.T) {
	tests := map[string]struct {
		text      string
		wantWire  AtomWire
		wantTerms []Term
	}{
		"text between the holes, a term read twice is one argument": {
			text:      "$x' = $x + $x",
			wantWire:  AtomWire{Text: []string{"", " = ", " + ", ""}, Holes: []int{0, 1, 1}, Primed: []bool{true, false}},
			wantTerms: []Term{post("x"), pre("x")},
		},
		"a path is primed by its root": {
			text:      "${m'[k].f} > 0",
			wantWire:  AtomWire{Text: []string{"", " > 0"}, Holes: []int{0}, Primed: []bool{true}},
			wantTerms: []Term{Field{Of: Index{Map: post("m"), Key: pre("k")}, Name: "f"}},
		},
		"the space that ends a hole before a name is the glue's too": {
			text:      "$x' in $xs",
			wantWire:  AtomWire{Text: []string{"", " in ", ""}, Holes: []int{0, 1}, Primed: []bool{true, false}},
			wantTerms: []Term{post("x"), pre("xs")},
		},
		"the space that ends a term hole before a name is the glue's too": {
			text:      "${m[k]}foo",
			wantWire:  AtomWire{Text: []string{"", " foo"}, Holes: []int{0}, Primed: []bool{false}},
			wantTerms: []Term{Index{Map: pre("m"), Key: pre("k")}},
		},
		"an atom under a binder reads its index as an argument": {
			text:      "@exists(v : T) ($v > 0)",
			wantWire:  AtomWire{Text: []string{"", " > 0"}, Holes: []int{0}, Primed: []bool{false}},
			wantTerms: []Term{Bound{Index: 0}},
		},
		"no holes": {
			text:      "it rains",
			wantWire:  AtomWire{Text: []string{"it rains"}, Holes: []int{}, Primed: []bool{}},
			wantTerms: nil,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			f, err := ParseStep2(tt.text)
			if err != nil {
				t.Fatal(err)
			}
			a := firstAtom(f)

			// Execute
			gotWire, gotTerms, err := Wire(a)

			// Assert
			if err != nil {
				t.Fatalf("Wire(%q): %v", tt.text, err)
			}
			if diff := cmp.Diff(tt.wantWire, gotWire); diff != "" {
				t.Errorf("Wire(%q) wire mismatch (-want +got):\n%s", tt.text, diff)
			}
			if diff := cmp.Diff(tt.wantTerms, gotTerms); diff != "" {
				t.Errorf("Wire(%q) terms mismatch (-want +got):\n%s", tt.text, diff)
			}
		})
	}
}

func TestWireIsTheJSONOfTheProtocol(t *testing.T) {
	// Setup
	w := AtomWire{Text: []string{"", " > 0"}, Holes: []int{0}, Primed: []bool{false}}

	// Execute
	got, err := json.Marshal(w)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(got, &keys); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"text", "holes", "primed"} {
		if _, ok := keys[k]; !ok {
			t.Errorf("json %s has no %q", got, k)
		}
	}
}

func TestWireRefuses(t *testing.T) {
	tests := map[string]struct {
		atom Atom
		want string
	}{
		"a prime on a key, not on the root": {
			atom: Atom{Parts: []Part{Hole{Term: Index{Map: pre("m"), Key: post("k")}}, Text(" > 0")}},
			want: "only the variable a term starts from may be primed",
		},
		"a prime on a field's record below an index": {
			atom: Atom{Parts: []Part{Hole{Term: Field{Of: Index{Map: post("m"), Key: post("k")}, Name: "f"}}}},
			want: "only the variable a term starts from may be primed",
		},
		"a part that is neither text nor a hole": {
			atom: Atom{Parts: []Part{nil}},
			want: "clause.Wire",
		},
		"a prime inside an argument of a function": {
			atom: Atom{Parts: []Part{Hole{Term: App{Fn: "f", Args: []Term{post("x")}}}}},
			want: "only the variable a term starts from may be primed",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, _, err := Wire(tt.atom)

			// Assert
			assertErrorContains(t, err, tt.want)
		})
	}
}

// firstAtom is the first atom of f, under any ∃.
func firstAtom(f And) Atom {
	for _, c := range f.Conjuncts {
		switch c := c.(type) {
		case Atom:
			return c
		case Exists:
			return firstAtom(c.Body)
		}
	}
	return Atom{}
}

func TestPiecesAndAtomOfAreInverse(t *testing.T) {
	tests := map[string]struct {
		text       string
		wantPieces []string
	}{
		"no hole":                          {text: "a < b", wantPieces: []string{"a < b"}},
		"holes reading one argument twice": {text: "$a と $b と $a", wantPieces: []string{"", "と ", "と ", ""}},
		"text after a hole, not spaced":    {text: "$x が多い", wantPieces: []string{"", "が多い"}},
		"a hole of a term":                 {text: "${m[k].f'} = $n", wantPieces: []string{"", " = ", ""}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			f, err := ParseStep2(tt.text)
			if err != nil {
				t.Fatal(err)
			}
			a := f.Conjuncts[0].(Atom)
			w, args, err := Wire(a)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			pieces := Pieces(a)
			back, err := AtomOf(pieces, w.Holes, args)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if d := cmp.Diff(tt.wantPieces, pieces); d != "" {
				t.Errorf("Pieces mismatch (-want +got):\n%s", d)
			}
			if d := cmp.Diff(normalAtom(a), back); d != "" {
				t.Errorf("AtomOf mismatch (-want +got):\n%s", d)
			}
		})
	}
}

func TestAtomOfRefuses(t *testing.T) {
	tests := map[string]struct {
		pieces []string
		holes  []int
		args   []Term
		want   string
	}{
		"pieces not one more than holes": {pieces: []string{"a"}, holes: []int{0}, args: []Term{Free{Name: "x"}}, want: "one piece more"},
		"a hole of no argument":          {pieces: []string{"", ""}, holes: []int{1}, args: []Term{Free{Name: "x"}}, want: "reads argument 1"},
		"an argument no hole reads":      {pieces: []string{"", ""}, holes: []int{0}, args: []Term{Free{Name: "x"}, Free{Name: "y"}}, want: "argument 1 is read by no hole"},
		"arguments out of the order of the holes": {pieces: []string{"", " ", ""}, holes: []int{1, 0}, args: []Term{Free{Name: "x"}, Free{Name: "y"}},
			want: "hole 0 reads argument 1 before argument 0"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := AtomOf(tt.pieces, tt.holes, tt.args)

			// Assert
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("AtomOf error = %v, want one mentioning %q", err, tt.want)
			}
		})
	}
}

func TestAtomOverReadsEachArgumentOnceInTheOrderItsHolesFirstCome(t *testing.T) {
	// Setup
	m, n := Free{Name: "m"}, Free{Name: "n"}
	tests := map[string]struct {
		holes   []int
		want    Atom
		wantErr bool
	}{
		"in order":         {[]int{0, 1}, Atom{Parts: []Part{Text("f("), Hole{Term: m}, Text(", "), Hole{Term: n}, Text(")")}}, false},
		"out of order":     {[]int{1, 0}, Atom{Parts: []Part{Text("f("), Hole{Term: n}, Text(", "), Hole{Term: m}, Text(")")}}, false},
		"an argument none": {[]int{0, 2}, Atom{}, true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := AtomOver([]string{"f(", ", ", ")"}, tt.holes, []Term{m, n})

			// Assert
			if (err != nil) != tt.wantErr || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("AtomOver = %+v, %v; want %+v, an error %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
