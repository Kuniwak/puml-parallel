package clause

import "testing"

func TestAppliedInConstructFindsAFunctionAppliedInABuiltinsArgument(t *testing.T) {
	n := Free{Name: "n", Primed: true}
	next := App{Fn: "next", Args: []Term{Free{Name: "n"}}}
	tests := map[string]struct {
		f      And
		wantFn string
		wantOk bool
	}{
		"an argument applying it":   {AndOf(Builtin{Op: OpEq, Args: []Term{n, next}}), "next", true},
		"a key applying it":         {AndOf(Builtin{Op: OpEq, Args: []Term{n, Index{Map: Free{Name: "m"}, Key: next}}}), "next", true},
		"inside an ∃":               {AndOf(Exists{Hint: "k", Type: "K", Body: AndOf(Builtin{Op: OpEq, Args: []Term{n, next}})}), "next", true},
		"an atom applying it, none": {AndOf(Atom{Parts: []Part{Hole{Term: next}}}), "", false},
		"a builtin applying none":   {AndOf(Builtin{Op: OpEq, Args: []Term{n, Free{Name: "n"}}}), "", false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, fn, ok := AppliedInConstruct(tt.f)

			// Assert
			if fn != tt.wantFn || ok != tt.wantOk {
				t.Errorf("AppliedInConstruct() = %q, %v; want %q, %v", fn, ok, tt.wantFn, tt.wantOk)
			}
		})
	}
}
