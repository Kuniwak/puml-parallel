package clause

import (
	"errors"
	"testing"
)

func TestPrintWritesTheSurfaceSyntax(t *testing.T) {
	tests := map[string]struct {
		f    Formula
		want string
	}{
		"true": {
			f:    And{},
			want: "",
		},
		"an ∃ with no hint names its variable v": {
			f:    and(Exists{Type: "T", Body: and(eq(Bound{0}, pre("v")))}),
			want: "@exists(v2 : T) (@eq(v2, v))",
		},
		"name holes and text": {
			f:    and(atom(hole(post("在庫")), Text(" = "), hole(pre("在庫")), Text(" - "), hole(pre("数量")))),
			want: "$在庫' = $在庫 - $数量",
		},
		"a space between a hole and a letter": {
			f:    and(atom(hole(pre("在庫")), Text("が"))),
			want: "$在庫 が",
		},
		"a term hole": {
			f:    and(atom(hole(Field{Of: Index{Map: post("m"), Key: pre("k")}, Name: "f"}))),
			want: "${m'[k].f}",
		},
		"a space between a term hole and a letter": {
			f:    and(atom(hole(Field{Of: Index{Map: pre("m"), Key: pre("k")}, Name: "f"}), Text("が 0"))),
			want: "${m[k].f} が 0",
		},
		"conjuncts and builtins": {
			f:    and(eq(pre("x"), post("y")), Builtin{Op: OpAt, Args: []Term{pre("i")}, States: []string{"s"}}, Builtin{Op: OpFrame, Args: []Term{post("m"), pre("m"), pre("k")}}),
			want: "@eq(x, y') ∧ @at(i, s) ∧ @frame(m', m, k)",
		},
		"an ∃ keeps its hint when it captures nothing": {
			f:    Exists{Hint: "v", Type: "T", Body: and(eq(Bound{0}, pre("x")))},
			want: "@exists(v : T) (@eq(v, x))",
		},
		"an ∃ takes a fresh name when its hint would capture": {
			f:    Exists{Hint: "x", Type: "T", Body: and(eq(Bound{0}, pre("x")))},
			want: "@exists(x2 : T) (@eq(x2, x))",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := Print(tt.f)

			// Assert
			if err != nil {
				t.Fatalf("Print() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("Print() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseOfPrintIsTheFormula(t *testing.T) {
	tests := map[string]Formula{
		"text after a hole that starts with a space and a letter":      and(atom(hole(pre("x")), Text(" が"))),
		"text after a hole that starts with a letter":                  and(atom(hole(pre("x")), Text("が"))),
		"text after a term hole that starts with a letter":             and(atom(hole(Field{Of: pre("m"), Name: "f"}), Text("が"))),
		"text after a term hole that starts with a space and a letter": and(atom(hole(Field{Of: pre("m"), Name: "f"}), Text(" が"))),
		"a prime in text after an unprimed hole":                       and(atom(hole(pre("x")), Text("'s"))),
		"a prime in text after a primed hole":                          and(atom(hole(post("x")), Text("'s"))),
		"a dollar before a digit":                                      and(atom(Text("costs $100"))),
		"a dollar before a letter":                                     and(atom(Text("$x is not a hole"))),
		"a dollar before a brace":                                      and(atom(Text("${x}"))),
		"a dollar at the end of text before a hole":                    and(atom(Text("$"), hole(pre("x")))),
		"text that starts with @ and a tool word":                      and(atom(Text("@eq(x, y)"))),
		"text that starts with @ and no tool word":                     and(atom(Text("@x"))),
		"a backslash before @":                                         and(atom(Text(`\@x`))),
		"@ later in text":                                              and(atom(Text("a @ b"))),
		"a backslash before a hole":                                    and(atom(Text(`a\`), hole(pre("x")))),
		"a backslash before a reserved character":                      and(atom(Text(`\;`))),
		"∧ and ; in text":                                              and(atom(Text("a ∧ b; c"))),
		"a literal in a hole":                                          and(atom(hole(Lit{Text: `{"a":[1,-0.5,"x\u003by"]}`}), Text(" > 0"))),
		"literals in a builtin":                                        and(eq(post("n"), Lit{Text: "0"}), eq(App{Fn: "f", Args: []Term{Lit{Text: "true"}}}, Lit{Text: `"\/'"`})),
		"parentheses in an ∃ body":                                     Exists{Hint: "v", Type: "T", Body: and(atom(Text(") f("), hole(Bound{0}), Text("(")))},
		"a backslash at the end of an ∃ body":                          Exists{Hint: "v", Type: "T", Body: and(atom(hole(Bound{0}), Text(`\`)))},
		"nested binders with one hint":                                 Exists{Hint: "v", Type: "T", Body: and(Exists{Hint: "v", Type: "T", Body: and(eq(Bound{0}, Bound{1}))})},
		"a binder whose hint is a free name inside":                    Exists{Hint: "x", Type: "T", Body: and(Exists{Hint: "x2", Type: "T", Body: and(eq(Bound{1}, pre("x")), eq(Bound{0}, pre("x2")))})},
		"an environment function":                                      and(atom(hole(App{Fn: "f", Args: []Term{pre("x"), post("y")}}), Text(" > 0"))),
		"a hole after a hole":                                          and(atom(hole(pre("x")), hole(pre("y")))),
		"an input function":                                            and(Builtin{Op: OpInputs, Function: "Jobs", Inputs: 1, Args: []Term{pre("n"), pre("job"), pre("prio")}}),
		"an input function of no state":                                and(Builtin{Op: OpInputs, Function: "Jobs", Args: []Term{pre("job")}}),
	}
	for name, f := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			text, err := Print(f)
			if err != nil {
				t.Fatalf("Print() error = %v", err)
			}

			// Execute
			step2, err := NeedsStep2(f)
			if err != nil {
				t.Fatal(err)
			}
			got, err := parseIn(text, step2)

			// Assert
			if err != nil {
				t.Fatalf("Parse(%q) error = %v", text, err)
			}
			if !AlphaEqual(got, f) {
				t.Errorf("Parse(Print(f)) = %#v, want %#v (printed %q)", got, f, text)
			}
		})
	}
}

func TestPrintIsPrintOfTheNormalForm(t *testing.T) {
	// Setup: nested ∧, an empty text and adjacent texts, which the normal
	// form flattens, drops and merges.
	f := and(and(atom(Text("a"), Text(""), Text("b"))), atom(hole(pre("x"))))
	want := "ab ∧ $x"

	// Execute
	got, err := Print(f)

	// Assert
	if err != nil || got != want {
		t.Errorf("Print(f) = %q, %v, want %q", got, err, want)
	}
}

func TestPrintRefusesAFormulaThatIsNotWellFormed(t *testing.T) {
	tests := map[string]struct {
		f    Formula
		want string
	}{
		"a dangling index":                   {f: and(eq(Bound{0}, pre("x"))), want: "clause.Print: clause.LocallyClosed: the index 0 is under 0 binders"},
		"a name that is no identifier":       {f: and(atom(hole(pre("a b")))), want: `clause.Print: clause.WellFormed: the variable: "a b" is not an identifier, which is letters, digits and _`},
		"a hint that is no name":             {f: Exists{Hint: "a b", Type: "T", Body: and(eq(Bound{0}, pre("x")))}, want: `clause.Print: clause.WellFormed: the hint of an ∃: "a b" is not an identifier, which is letters, digits and _`},
		"a name that starts with a digit":    {f: and(atom(hole(pre("1st")))), want: "a name does not start with a digit, as 1st does"},
		"a name that is a reserved word":     {f: and(eq(pre("true"), pre("x"))), want: "true is a reserved word"},
		"a field that is a reserved word":    {f: and(eq(Field{Of: pre("r"), Name: "false"}, pre("x"))), want: "false is a reserved word"},
		"a function that is a reserved word": {f: and(eq(App{Fn: "null"}, pre("x"))), want: "null is a reserved word"},
		"a literal not in canonical form":    {f: and(eq(pre("x"), Lit{Text: "1.00"})), want: "the literal 1.00 is not in its canonical form 1.0"},
		"a literal that is none":             {f: and(eq(pre("x"), Lit{Text: "nope"})), want: "expected a literal"},
		"a path from a literal":              {f: and(eq(Field{Of: Lit{Text: "{}"}, Name: "a"}, pre("x"))), want: "a path starts from a variable"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := Print(tt.f)

			// Assert
			assertErrorContains(t, err, tt.want)
		})
	}
}

func TestPrintOfParseIsTheTextAuthorsWrite(t *testing.T) {
	for _, text := range []string{
		"$在庫' = $在庫 - $数量",
		"$在庫 が $数量 以上ある",
		"${locations[from].在庫} > 0 ∧ @ne(from, to)",
		"costs $100",
		"@exists(v : T) (f($v) > 0) ∧ $y",
		"@update(m', m, k, v) ∧ @frame(m', m, k)",
	} {
		t.Run(text, func(t *testing.T) {
			// Setup
			f, err := ParseStep2(text)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			got, err := Print(f)

			// Assert
			if err != nil || got != text {
				t.Errorf("Print(Parse(%q)) = %q, %v", text, got, err)
			}
		})
	}
}

func TestPrintTerm(t *testing.T) {
	cases := []struct {
		name string
		t    Term
		want string
	}{
		{"a name", Free{Name: "x"}, "x"},
		{"a primed name", Free{Name: "x", Primed: true}, "x'"},
		{"an entry's field", Field{Of: Index{Map: Free{Name: "m"}, Key: Free{Name: "k"}}, Name: "v"}, "m[k].v"},
		{"an application", App{Fn: "f", Args: []Term{Free{Name: "a"}}}, "f(a)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Execute
			got, err := PrintTerm(c.t)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if got != c.want {
				t.Errorf("PrintTerm = %q, want %q", got, c.want)
			}
		})
	}
}

func TestPrintTermRefusesADanglingIndex(t *testing.T) {
	// Execute
	_, err := PrintTerm(Bound{Index: 0})

	// Assert
	assertErrorContains(t, err, "binders")
}

// parseIn reads text by ParseStep2 when step2, by Parse otherwise.
func parseIn(text string, step2 bool) (And, error) {
	if step2 {
		return ParseStep2(text)
	}
	return Parse(text)
}

func TestPrintTermWithShouldWriteEachFreeVariableAsGiven(t *testing.T) {
	// Setup
	term := Index{Map: Free{Name: "m", Primed: true}, Key: Lit{Text: "'k'"}}

	// Execute
	got, err := PrintTermWith(term, func(v Free) string { return "<" + v.Name + ">" })

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if want := "<m>['k']"; got != want {
		t.Errorf("PrintTermWith() = %q, want %q", got, want)
	}
}

func TestNeedsStep2SaysWhetherOnlyTheGrammarOfStep2WritesTheFormula(t *testing.T) {
	tests := map[string]struct {
		f       Formula
		want    bool
		wantErr error
	}{
		"true":                                  {f: And{}, want: false},
		"an atom":                               {f: and(atom(Text("a"), hole(pre("x")))), want: false},
		"a builtin":                             {f: and(eq(pre("x"), pre("y"))), want: true},
		"an ∃":                                  {f: and(Exists{Type: "T", Body: and(atom(Text("a")))}), want: true},
		"an atom beside an ∃":                   {f: and(atom(Text("a")), Exists{Type: "T", Body: and(atom(Text("b")))}), want: true},
		"a builtin in a nested ∧":               {f: and(and(eq(pre("x"), pre("y")))), want: true},
		"an atom with an access hole":           {f: and(atom(hole(Index{Map: pre("m"), Key: pre("k")}))), want: true},
		"an atom with a call hole":              {f: and(atom(hole(App{Fn: "f"}))), want: true},
		"an unprimed hole before a prime":       {f: and(atom(hole(pre("x")), Text("'s"))), want: true},
		"a primed hole before a prime":          {f: and(atom(hole(post("x")), Text("'s"))), want: false},
		"an any value, which no grammar writes": {f: and(AnyValue{Var: post("x"), Type: "N"}), wantErr: ErrGlueSpelled},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := NeedsStep2(tt.f)

			// Assert
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NeedsStep2(%#v) error = %v, want %v", tt.f, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("NeedsStep2(%#v) = %v, want %v", tt.f, got, tt.want)
			}
		})
	}
}

func TestWrittenAsTermHoleSaysWhenPrintWritesDollarBrace(t *testing.T) {
	tests := map[string]struct {
		name          string
		primed, isVar bool
		next          rune
		want          bool
	}{
		"a variable":                      {name: "x", isVar: true, want: false},
		"no variable":                     {isVar: false, want: true},
		"a name not starting as a hole's": {name: "1x", isVar: true, want: true},
		"an unprimed name before a prime": {name: "x", isVar: true, next: '\'', want: true},
		"a primed name before a prime":    {name: "x", primed: true, isVar: true, next: '\'', want: false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := WrittenAsTermHole(tt.name, tt.primed, tt.isVar, tt.next)

			// Assert
			if got != tt.want {
				t.Errorf("WrittenAsTermHole() = %v, want %v", got, tt.want)
			}
		})
	}
}
