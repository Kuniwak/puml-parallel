package clause

import (
	"reflect"
	"testing"
)

func TestMergedTextJoinsEachRunOfTexts(t *testing.T) {
	n := Hole{Term: Free{Name: "n"}}
	tests := map[string]struct{ parts, want []Part }{
		"a run, one text":       {[]Part{Text("a"), Text("b"), n, Text("c")}, []Part{Text("ab"), n, Text("c")}},
		"no run, left as it is": {[]Part{n, Text("c")}, []Part{n, Text("c")}},
		"no part, none":         {nil, nil},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := MergedText(tt.parts)

			// Assert
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("MergedText() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestCallPartsWritesTheCall(t *testing.T) {
	n := Free{Name: "n"}
	tests := map[string]struct {
		app  App
		want []Part
	}{
		"no argument":         {App{Fn: "f"}, []Part{Text("f("), Text(")")}},
		"a variable, a hole":  {App{Fn: "f", Args: []Term{n}}, []Part{Text("f("), Hole{Term: n}, Text(")")}},
		"a literal, its text": {App{Fn: "f", Args: []Term{Lit{Text: "1"}, n}}, []Part{Text("f("), Text("1"), Text(", "), Hole{Term: n}, Text(")")}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := CallParts(tt.app)

			// Assert
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("CallParts() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestAppliedInIsTheFirstFunctionATermApplies(t *testing.T) {
	m, k := Free{Name: "m"}, Free{Name: "k"}
	tests := map[string]struct {
		t      Term
		wantFn string
		wantOk bool
	}{
		"an application":    {App{Fn: "f"}, "f", true},
		"a key applying it": {Index{Map: m, Key: App{Fn: "g"}}, "g", true},
		"a field of one":    {Field{Of: App{Fn: "h"}, Name: "a"}, "h", true},
		"an access, none":   {Index{Map: m, Key: k}, "", false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			fn, ok := AppliedIn(tt.t)

			// Assert
			if fn != tt.wantFn || ok != tt.wantOk {
				t.Errorf("AppliedIn() = %q, %v; want %q, %v", fn, ok, tt.wantFn, tt.wantOk)
			}
		})
	}
}

func TestLiteralHoleFindsAHoleHoldingALiteral(t *testing.T) {
	n := Hole{Term: Free{Name: "n"}}
	tests := map[string]struct {
		f      And
		want   Lit
		wantOk bool
	}{
		"a literal":   {AndOf(Atom{Parts: []Part{n, Hole{Term: Lit{Text: "3"}}}}), Lit{Text: "3"}, true},
		"inside an ∃": {AndOf(Exists{Hint: "k", Type: "K", Body: AndOf(Atom{Parts: []Part{Hole{Term: Lit{Text: "3"}}}})}), Lit{Text: "3"}, true},
		"none":        {AndOf(Atom{Parts: []Part{n}}), Lit{}, false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, ok := LiteralHole(tt.f)

			// Assert
			if got != tt.want || ok != tt.wantOk {
				t.Errorf("LiteralHole() = %v, %v; want %v, %v", got, ok, tt.want, tt.wantOk)
			}
		})
	}
}
