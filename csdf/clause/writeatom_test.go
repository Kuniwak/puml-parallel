package clause

import (
	"errors"
	"testing"
)

func TestWriteAtomWritesTheTextOfAnAtomAsADiagramHoldsIt(t *testing.T) {
	tests := map[string]struct {
		a    Atom
		want string
	}{
		"text alone":                          {a: atom(Text("在庫が ∧ 残る")), want: `在庫が \∧ 残る`},
		"name holes and text":                 {a: atom(hole(post("在庫")), Text(" = "), hole(pre("在庫"))), want: "$在庫' = $在庫"},
		"a space between a hole and a letter": {a: atom(hole(pre("在庫")), Text("が")), want: "$在庫 が"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := WriteAtom(tt.a)

			// Assert
			if err != nil || got != tt.want {
				t.Errorf("WriteAtom() = %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}

func TestWriteAtomRefusesAHoleOnlyAGlueWrites(t *testing.T) {
	// Setup
	a := atom(hole(Field{Of: Index{Map: pre("m"), Key: pre("k")}, Name: "f"}))

	// Execute
	_, err := WriteAtom(a)

	// Assert
	if !errors.Is(err, ErrGlueSpelled) {
		t.Errorf("WriteAtom() error = %v, want %v", err, ErrGlueSpelled)
	}
}

func TestWrittenTextWritesAClauseItsGlueWrote(t *testing.T) {
	tests := map[string]struct {
		f    And
		want string
		err  error
	}{
		"no conjunct": {f: and(), want: ""},
		"one atom":    {f: and(atom(hole(pre("x")), Text(" > 0"))), want: "$x > 0"},
		"two atoms":   {f: and(atom(Text("a")), atom(Text("b"))), err: ErrNotWritten},
		"a construct": {f: and(eq(pre("x"), post("x"))), err: ErrNotWritten},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := WrittenText(tt.f)

			// Assert
			if !errors.Is(err, tt.err) || (tt.err == nil) != (err == nil) || got != tt.want {
				t.Errorf("WrittenText() = %q, %v, want %q, %v", got, err, tt.want, tt.err)
			}
		})
	}
}
