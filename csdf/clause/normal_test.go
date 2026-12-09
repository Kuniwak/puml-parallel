package clause

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestNormalize(t *testing.T) {
	tests := map[string]struct {
		f    Formula
		want And
	}{
		"flattens nested conjunctions": {
			f:    and(and(atom(Text("a")), and(atom(Text("b")))), atom(Text("c"))),
			want: and(atom(Text("a")), atom(Text("b")), atom(Text("c"))),
		},
		"a lone conjunct is a conjunction": {
			f:    atom(Text("a")),
			want: and(atom(Text("a"))),
		},
		"merges adjacent text and drops empty text": {
			f:    atom(Text("a"), Text(""), Text("b"), hole(pre("x")), Text("")),
			want: and(atom(Text("ab"), hole(pre("x")))),
		},
		"normalizes an ∃ body": {
			f:    Exists{Hint: "v", Type: "T", Body: and(and(atom(Text("a"))))},
			want: and(Exists{Hint: "v", Type: "T", Body: and(atom(Text("a")))}),
		},
		"no arguments are no arguments": {
			f:    atom(hole(App{Fn: "f", Args: []Term{}})),
			want: and(atom(hole(App{Fn: "f"}))),
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := Normalize(tt.f)

			// Assert
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("Normalize() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAlphaEqual(t *testing.T) {
	tests := map[string]struct {
		a, b Formula
		want bool
	}{
		"hints carry no meaning": {
			a:    Exists{Hint: "v", Type: "T", Body: and(Builtin{Op: OpEq, Args: []Term{Bound{0}, pre("x")}})},
			b:    Exists{Hint: "w", Type: "T", Body: and(Builtin{Op: OpEq, Args: []Term{Bound{0}, pre("x")}})},
			want: true,
		},
		"up to the normal form": {
			a:    and(and(atom(Text("a"), Text("b"))), atom(hole(App{Fn: "f"}))),
			b:    and(atom(Text("ab")), atom(hole(App{Fn: "f", Args: []Term{}}))),
			want: true,
		},
		"a bound variable is not a free one": {
			a:    Exists{Hint: "x", Type: "T", Body: and(Builtin{Op: OpEq, Args: []Term{Bound{0}, pre("x")}})},
			b:    Exists{Hint: "x", Type: "T", Body: and(Builtin{Op: OpEq, Args: []Term{pre("x"), pre("x")}})},
			want: false,
		},
		"free names matter": {
			a:    atom(hole(pre("x"))),
			b:    atom(hole(pre("y"))),
			want: false,
		},
		"so do primes": {
			a:    atom(hole(pre("x"))),
			b:    atom(hole(post("x"))),
			want: false,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := AlphaEqual(tt.a, tt.b)

			// Assert
			if got != tt.want {
				t.Errorf("AlphaEqual() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEqualAsWrittenComparesClausesAsWritten(t *testing.T) {
	gt := func(hint string) And {
		return And{Conjuncts: []Formula{Exists{Hint: hint, Type: "Int", Body: And{Conjuncts: []Formula{
			Atom{Parts: []Part{Hole{Term: Bound{Index: 0}}, Text(" > 0")}}}}}}}
	}
	atom := func(text string) Formula { return Atom{Parts: []Part{Text(text)}} }
	tests := map[string]struct {
		a, b And
		want bool
	}{
		"one clause":                                {a: gt("x"), b: gt("x"), want: true},
		"no conjunct, held as nil or as empty":      {a: And{}, b: And{Conjuncts: []Formula{}}, want: true},
		"alpha-equal, its binder named apart":       {a: gt("x"), b: gt("y"), want: false},
		"the same conjuncts written in other order": {a: And{Conjuncts: []Formula{atom("p"), atom("q")}}, b: And{Conjuncts: []Formula{atom("q"), atom("p")}}, want: false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := EqualAsWritten(tt.a, tt.b)

			// Assert
			if got != tt.want {
				t.Errorf("EqualAsWritten = %v, want %v", got, tt.want)
			}
		})
	}
}
