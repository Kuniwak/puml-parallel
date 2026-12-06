package clause

import "testing"

func eq(a, b Term) Builtin { return Builtin{Op: OpEq, Args: []Term{a, b}} }

func TestClose(t *testing.T) {
	tests := map[string]struct {
		f    Formula
		v    Free
		want Exists
	}{
		"the variable becomes the nearest index": {
			f:    and(eq(pre("v"), pre("x"))),
			v:    pre("v"),
			want: Exists{Hint: "v", Type: "T", Body: and(eq(Bound{0}, pre("x")))},
		},
		"under a nested binder it is one index further": {
			f:    and(Exists{Hint: "k", Type: "T", Body: and(Builtin{Op: OpIn, Args: []Term{Bound{0}, pre("m")}})}),
			v:    pre("m"),
			want: Exists{Hint: "m", Type: "T", Body: and(Exists{Hint: "k", Type: "T", Body: and(Builtin{Op: OpIn, Args: []Term{Bound{0}, Bound{1}}})})},
		},
		"the value after the step stays free": {
			f:    and(eq(post("v"), pre("v"))),
			v:    pre("v"),
			want: Exists{Hint: "v", Type: "T", Body: and(eq(post("v"), Bound{0}))},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := Close(tt.f, tt.v, "T")

			// Assert
			if err != nil {
				t.Fatalf("Close() error = %v", err)
			}
			if !AlphaEqual(got, tt.want) {
				t.Errorf("Close() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestOpen(t *testing.T) {
	tests := map[string]struct {
		e    Exists
		t    Term
		want And
	}{
		"the nearest index becomes the term": {
			e:    Exists{Type: "T", Body: and(eq(Bound{0}, pre("x")))},
			t:    Field{Of: pre("r"), Name: "f"},
			want: and(eq(Field{Of: pre("r"), Name: "f"}, pre("x"))),
		},
		"under a nested binder, the index one further": {
			e:    Exists{Type: "T", Body: and(Exists{Type: "T", Body: and(eq(Bound{0}, Bound{1}))})},
			t:    pre("m"),
			want: and(Exists{Type: "T", Body: and(eq(Bound{0}, pre("m")))}),
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := Open(tt.e, tt.t)

			// Assert
			if err != nil {
				t.Fatalf("Open() error = %v", err)
			}
			if !AlphaEqual(got, tt.want) {
				t.Errorf("Open() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestCloseThenOpenGivesBackTheFormula(t *testing.T) {
	// Setup
	f := and(eq(pre("v"), pre("x")), Exists{Type: "T", Body: and(eq(Bound{0}, pre("v")))})
	e, err := Close(f, pre("v"), "T")
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := Open(e, pre("v"))

	// Assert
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	if !AlphaEqual(got, f) {
		t.Errorf("Open(Close(f)) = %#v, want %#v", got, f)
	}
}

func TestSubstitute(t *testing.T) {
	tests := map[string]struct {
		f    Formula
		v    Free
		t    Term
		want Formula
	}{
		"never captures": {
			f:    Exists{Hint: "v", Type: "T", Body: and(eq(Bound{0}, pre("x")))},
			v:    pre("x"),
			t:    pre("v"),
			want: Exists{Hint: "v", Type: "T", Body: and(eq(Bound{0}, pre("v")))},
		},
		"touches only the given priming": {
			f:    and(eq(post("x"), pre("x"))),
			v:    pre("x"),
			t:    Index{Map: pre("m"), Key: pre("k")},
			want: and(eq(post("x"), Index{Map: pre("m"), Key: pre("k")})),
		},
		"leaves other variables as they were": {
			f:    and(atom(hole(App{Fn: "f"}), Text(" = "), hole(pre("y")))),
			v:    pre("x"),
			t:    pre("z"),
			want: and(atom(hole(App{Fn: "f"}), Text(" = "), hole(pre("y")))),
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := Substitute(tt.f, tt.v, tt.t)

			// Assert
			if err != nil {
				t.Fatalf("Substitute() error = %v", err)
			}
			if !AlphaEqual(got, tt.want) {
				t.Errorf("Substitute() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestSubstituteAll(t *testing.T) {
	tests := map[string]struct {
		f     Formula
		bound map[Free]Term
		want  Formula
	}{
		"replaces each variable at once": {
			f:     and(eq(pre("x"), pre("y"))),
			bound: map[Free]Term{pre("x"): pre("y"), pre("y"): pre("x")},
			want:  and(eq(pre("y"), pre("x"))),
		},
		"touches only the given priming": {
			f:     and(eq(post("x"), pre("x"))),
			bound: map[Free]Term{pre("x"): pre("z")},
			want:  and(eq(post("x"), pre("z"))),
		},
		"shifts a term's indices past the binders it goes under": {
			f:     Exists{Hint: "k", Type: "T", Body: and(eq(Bound{0}, pre("x")))},
			bound: map[Free]Term{pre("x"): Bound{0}},
			want:  Exists{Hint: "k", Type: "T", Body: and(eq(Bound{0}, Bound{1}))},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := SubstituteAll(tt.f, tt.bound)

			// Assert
			if !AlphaEqual(got, tt.want) {
				t.Errorf("SubstituteAll() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestShift(t *testing.T) {
	tests := map[string]struct {
		t     Term
		depth int
		want  Term
	}{
		"an index moves past the binders": {t: Bound{1}, depth: 2, want: Bound{3}},
		"a free variable stays":           {t: pre("x"), depth: 2, want: pre("x")},
		"indices inside a term move":      {t: Index{Map: Bound{0}, Key: pre("k")}, depth: 1, want: Index{Map: Bound{1}, Key: pre("k")}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := Shift(tt.t, tt.depth)

			// Assert
			if got != tt.want {
				t.Errorf("Shift() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestBindingRefusesWhatBreaksItsPreconditions(t *testing.T) {
	dangling := and(eq(Bound{0}, pre("x")))
	tests := map[string]struct {
		call func() error
		want string
	}{
		"Close of a formula with a dangling index": {call: func() error { _, err := Close(dangling, pre("v"), "T"); return err }, want: "clause.Close: clause.LocallyClosed: the index 0 is under 0 binders"},
		"Close of a primed variable":               {call: func() error { _, err := Close(and(eq(post("v"), pre("x"))), post("v"), "T"); return err }, want: "clause.Close: v' is the value after the step"},
		"Open of an ∃ with a dangling index": {call: func() error {
			_, err := Open(Exists{Type: "T", Body: and(eq(Bound{1}, pre("x")))}, pre("y"))
			return err
		}, want: "clause.Open: clause.LocallyClosed: the index 1 is under 1 binders"},
		"Open with a term that has an index": {call: func() error {
			_, err := Open(Exists{Type: "T", Body: and(eq(Bound{0}, pre("x")))}, Bound{0})
			return err
		}, want: "clause.Open: the term: clause.LocallyClosed"},
		"Substitute into a dangling index":    {call: func() error { _, err := Substitute(dangling, pre("x"), pre("y")); return err }, want: "clause.Substitute: clause.LocallyClosed"},
		"Substitute a term that has an index": {call: func() error { _, err := Substitute(and(eq(pre("x"), pre("y"))), pre("x"), Bound{0}); return err }, want: "clause.Substitute: the term: clause.LocallyClosed"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			err := tt.call()

			// Assert
			assertErrorContains(t, err, tt.want)
		})
	}
}

func TestLocallyClosed(t *testing.T) {
	tests := map[string]struct {
		f    Formula
		want bool
	}{
		"free variables only":  {f: and(eq(pre("x"), pre("y"))), want: true},
		"an index its ∃ binds": {f: Exists{Type: "T", Body: and(eq(Bound{0}, pre("y")))}, want: true},
		"a dangling index":     {f: and(eq(Bound{0}, pre("y"))), want: false},
		"an index one too far": {f: Exists{Type: "T", Body: and(eq(Bound{1}, pre("y")))}, want: false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			err := LocallyClosed(tt.f)

			// Assert
			if (err == nil) != tt.want {
				t.Errorf("LocallyClosed() = %v, want closed = %v", err, tt.want)
			}
		})
	}
}

func TestOperationsRefuseAFormulaOfUnknownShapeWithoutPanicking(t *testing.T) {
	// Setup
	broken := And{Conjuncts: []Formula{nil}}
	tests := map[string]func() error{
		"Print":      func() error { _, err := Print(broken); return err },
		"Close":      func() error { _, err := Close(broken, pre("v"), "T"); return err },
		"Open":       func() error { _, err := Open(Exists{Hint: "v", Type: "T", Body: broken}, pre("y")); return err },
		"Substitute": func() error { _, err := Substitute(broken, pre("x"), pre("y")); return err },
	}
	for name, call := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			err := call()

			// Assert
			assertErrorContains(t, err, "an unknown formula")
		})
	}
}
