package clause

import "testing"

func TestWellFormed(t *testing.T) {
	tests := map[string]struct {
		f    Formula
		want string // a part of the error, or "" for a well-formed formula
	}{
		"a parsed clause":               {f: and(atom(hole(pre("x")), Text(" > 0")), Exists{Hint: "v", Type: "T", Body: and(eq(Bound{0}, pre("x")))}), want: ""},
		"true":                          {f: And{}, want: ""},
		"a name that is no identifier":  {f: and(atom(hole(pre("a b")))), want: "the variable: \"a b\" is not an identifier"},
		"an empty name":                 {f: and(atom(hole(pre("")))), want: "the variable: \"\" is not an identifier"},
		"a field with no name":          {f: and(atom(hole(Field{Of: pre("r")}))), want: "the field: \"\" is not an identifier"},
		"a function with no name":       {f: and(atom(hole(App{}))), want: "the function: \"\" is not an identifier"},
		"an empty atom":                 {f: and(atom()), want: "an empty atom"},
		"empty text":                    {f: and(atom(Text(""), hole(pre("x")))), want: "empty text in an atom"},
		"a hint that is no name":        {f: Exists{Hint: "a b", Type: "T", Body: and(eq(Bound{0}, pre("x")))}, want: "the hint of an ∃: \"a b\" is not an identifier"},
		"an ∃ with no hint":             {f: Exists{Type: "T", Body: and(eq(Bound{0}, pre("x")))}, want: ""},
		"an ∃ without a type":           {f: Exists{Hint: "v", Body: and(eq(Bound{0}, pre("x")))}, want: "the type of the ∃ v: types.Parse: \"\" is no type"},
		"an empty ∃ body":               {f: Exists{Hint: "v", Type: "T"}, want: "the ∃ v has an empty body"},
		"a dangling index":              {f: and(eq(Bound{0}, pre("x"))), want: "clause.LocallyClosed: the index 0 is under 0 binders"},
		"a builtin of the wrong arity":  {f: and(Builtin{Op: OpEq, Args: []Term{pre("x")}}), want: "@eq takes 2 terms, not 1"},
		"an unknown builtin":            {f: and(Builtin{Op: "foo", Args: []Term{pre("x")}}), want: "an unknown builtin @foo"},
		"@at without a state":           {f: and(Builtin{Op: OpAt, Args: []Term{pre("x")}}), want: "@at: no state"},
		"@at with a state twice":        {f: and(Builtin{Op: OpAt, Args: []Term{pre("x")}, States: []string{"s", "s"}}), want: "@at: the state s twice"},
		"a state on another builtin":    {f: and(Builtin{Op: OpEq, Args: []Term{pre("x"), pre("y")}, States: []string{"s", "t"}}), want: "@eq: the states s, t, but it takes none"},
		"a path from a function":        {f: and(atom(hole(Index{Map: App{Fn: "f"}, Key: pre("k")}))), want: "a path starts from a variable"},
		"a nil term":                    {f: and(atom(Hole{})), want: "an unknown term"},
		"@inputs giving no field":       {f: and(Builtin{Op: OpInputs, Function: "G", Inputs: 1, Args: []Term{pre("n")}}), want: "@inputs of G gives no field"},
		"@inputs of no function":        {f: and(Builtin{Op: OpInputs, Args: []Term{pre("x")}}), want: "@inputs: the function: \"\" is not an identifier"},
		"a function on another builtin": {f: and(Builtin{Op: OpEq, Args: []Term{pre("x"), pre("y")}, Function: "G"}), want: "@eq: the function G, but it takes none"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			err := WellFormed(tt.f)

			// Assert
			if tt.want == "" {
				if err != nil {
					t.Errorf("WellFormed() = %v, want nil", err)
				}
				return
			}
			assertErrorContains(t, err, tt.want)
		})
	}
}
