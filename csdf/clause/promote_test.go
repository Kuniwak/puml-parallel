package clause

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

// step is @promote of Step($n, $job) | m, k, a → b, binding n.
func step() Promote {
	return Promote{
		Op:   OpPromote,
		Body: And{Conjuncts: []Formula{Apply{Post: atom(Text("Step("), hole(pre("n")), Text(", "), hole(pre("job")), Text(")")), Out: []Output{{Var: post("n"), Key: "n"}}}}},
		Map:  pre("m"), Key: pre("k"),
		Source: "a", Target: "b", Locals: []string{"n"},
	}
}

// A promote binds the local names of its instance: a renaming reaches its
// map, its key and every other name of its body, never a local name.
func TestMapFormulaRenamesEveryNameOfAPromoteButTheLocalNamesItBinds(t *testing.T) {
	// Setup
	renamed := func(v Term, _ int) Term {
		if fv, ok := v.(Free); ok {
			return Free{Name: fv.Name + "_1", Primed: fv.Primed}
		}
		return v
	}

	// Execute
	got := MapFormula(step(), 0, renamed)

	// Assert
	want := step()
	want.Map, want.Key = pre("m_1"), pre("k_1")
	want.Body = And{Conjuncts: []Formula{Apply{Post: atom(Text("Step("), hole(pre("n")), Text(", "), hole(pre("job_1")), Text(")")), Out: []Output{{Var: post("n"), Key: "n"}}, Unchanged: []Term{}, Copies: []Copy{}, Reads: []Read{}}}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("MapFormula mismatch (-want +got):\n%s", diff)
	}
}

// The free variables of a promote are its map, its key and what its body
// reads but the local names it binds.
func TestFreeVarsOfAPromoteLeaveOutTheLocalNamesItBinds(t *testing.T) {
	// Execute
	got := FreeVars(step())

	// Assert
	want := []Free{{Name: "m"}, {Name: "k"}, {Name: "job"}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("FreeVars mismatch (-want +got):\n%s", diff)
	}
}

// A promote carries the local states its op names and no other, and its
// body is one apply, or none for a removal or an omitted local post.
func TestWellFormedRefusesAPromoteNoPromotionCouldWrite(t *testing.T) {
	cases := map[string]struct {
		edit    func(p *Promote)
		wantErr bool
	}{
		"a promote":                    {edit: func(*Promote) {}},
		"a promote of an omitted post": {edit: func(p *Promote) { p.Body = And{} }},
		"a create":                     {edit: func(p *Promote) { p.Op, p.Source = OpCreate, "" }},
		"a remove":                     {edit: func(p *Promote) { p.Op, p.Target, p.Body = OpRemove, "", And{} }},
		"a promote without its source": {edit: func(p *Promote) { p.Source = "" }, wantErr: true},
		"a create with a source":       {edit: func(p *Promote) { p.Op = OpCreate }, wantErr: true},
		"a remove with a body":         {edit: func(p *Promote) { p.Op, p.Target = OpRemove, "" }, wantErr: true},
		"a body of the atom written":   {edit: func(p *Promote) { p.Body = And{Conjuncts: []Formula{atom(Text("true"))}} }},
		"a body of a conjunction":      {edit: func(p *Promote) { p.Body = And{Conjuncts: []Formula{atom(Text("true")), atom(Text("true"))}} }, wantErr: true},
		"an op naming no term":         {edit: func(p *Promote) { p.Op = "join" }, wantErr: true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			p := step()
			c.edit(&p)

			// Execute
			err := WellFormed(p)

			// Assert
			if (err != nil) != c.wantErr {
				t.Errorf("WellFormed = %v, want an error: %v", err, c.wantErr)
			}
		})
	}
}

// Key writes a next-state term, which Print refuses, in the tools'
// notation, so that a tool orders every clause by one text.
func TestKeyWritesANextStateTermPrintRefuses(t *testing.T) {
	// Execute
	got, err := Key(And{Conjuncts: []Formula{step()}})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if want := "@promote(Step($n, $job) | m, k, a, b)"; got != want {
		t.Errorf("Key = %q, want %q", got, want)
	}
}

func TestOnePromoteIsThePromoteAPostIsWhenItIsOne(t *testing.T) {
	tests := map[string]struct {
		post   And
		wantOK bool
	}{
		"one next-state term":         {post: And{Conjuncts: []Formula{step()}}, wantOK: true},
		"one atom":                    {post: And{Conjuncts: []Formula{atom(Text("Inc()"))}}},
		"a term and another conjunct": {post: And{Conjuncts: []Formula{step(), atom(Text("Inc()"))}}},
		"none":                        {post: And{}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, ok := OnePromote(tt.post)

			// Assert
			if ok != tt.wantOK {
				t.Fatalf("OnePromote() ok = %v, want %v", ok, tt.wantOK)
			}
			if ok {
				if diff := cmp.Diff(step(), got); diff != "" {
					t.Errorf("OnePromote() (-want +got):\n%s", diff)
				}
			}
		})
	}
}

func TestPromoteOpValidIsTrueOfTheOpsOfTheNextStateTermsAlone(t *testing.T) {
	tests := map[string]struct {
		op   PromoteOp
		want bool
	}{
		"promote": {op: OpPromote, want: true},
		"create":  {op: OpCreate, want: true},
		"remove":  {op: OpRemove, want: true},
		"join":    {op: "join"},
		"none":    {op: ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := tt.op.Valid()

			// Assert
			if got != tt.want {
				t.Errorf("PromoteOp(%q).Valid() = %v, want %v", tt.op, got, tt.want)
			}
		})
	}
}
