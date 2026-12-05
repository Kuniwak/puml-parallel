package rendering_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
)

func TestMarkRefusesAClauseItsGlueDoesNotReadBackNamingItsPlace(t *testing.T) {
	// Setup
	guard, err := step2test.Clause("@eq(n, 0) ∧ $n は小さい")
	if err != nil {
		t.Fatal(err)
	}
	d := &core.Diagram{States: []string{"a"}, Edges: []core.Edge{{Src: "a", Dst: "a", Event: core.Event{Channel: "e"}, Guard: guard}}}

	// Execute
	_, err = rendering.Mark(d, gomarkers.Glue{})

	// Assert
	var ce *rendering.ClauseError
	if !errors.As(err, &ce) {
		t.Fatalf("want a *rendering.ClauseError, got %v", err)
	}
	if ce.Place != "a --> a : e" || ce.Role != core.RoleGuard || ce.Clause != "@eq(n, 0) ∧ $n は小さい" || ce.Err == nil {
		t.Errorf("got %+v", *ce)
	}
	var re *rendering.Error
	if !errors.As(err, &re) {
		t.Errorf("want a *rendering.Error in %v", err)
	}
}

func TestLiftedReadsAConjunctionOfNoMarkerAsItsConjunctsWhereALanguageIsRecorded(t *testing.T) {
	tests := map[string]struct {
		language *core.Language
		want     int
	}{
		"a diagram recording the glue's language (representative value)":    {&core.Language{Name: gomarkers.Language, Version: gomarkers.Markers}, 2},
		"a diagram recording no language, read as written (boundary value)": {nil, 1},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			post, err := step2test.Clause("$n' > 0 && $n' < 3")
			if err != nil {
				t.Fatal(err)
			}
			any, err := types.Parse("any")
			if err != nil {
				t.Fatal(err)
			}
			d := &core.Diagram{States: []string{"a"}, Vars: map[string][]string{"a": {"n"}}, Types: map[string]types.Type{"n": any},
				Init: "a", InitPost: post, Language: tt.language}
			raw, err := core.MarshalDiagram(d)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			lifted, err := rendering.Lifted(raw, gomarkers.Glue{})

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			got, err := core.UnmarshalDiagram(lifted)
			if err != nil {
				t.Fatal(err)
			}
			if n := len(got.InitPost.Conjuncts); n != tt.want {
				t.Errorf("want %d conjuncts, got %d: %v", tt.want, n, got.InitPost)
			}
		})
	}
}

func TestWriteClauseWritesAnAtomOfHintedHolesAsALetOfItsHints(t *testing.T) {
	m, k, x := clause.Free{Name: "m"}, clause.Free{Name: "k"}, clause.Free{Name: "x"}
	at := clause.Index{Map: m, Key: k}
	after := clause.Index{Map: clause.Free{Name: "m", Primed: true}, Key: k}
	atom := func(parts ...clause.Part) clause.And {
		return clause.And{Conjuncts: []clause.Formula{clause.Atom{Parts: parts}}}
	}
	tests := map[string]struct {
		f    clause.And
		want string
	}{
		"a hinted hole (representative value)": {
			atom(clause.Hole{Term: at, Hint: "x"}, clause.Text(" > 0")),
			"csdfbuiltin.Let($x > 0, $x, csdfbuiltin.Index($m, $k))",
		},
		"a hinted hole after the step, primed as the root of its term": {
			atom(clause.Hole{Term: after, Hint: "x"}, clause.Text(" > "), clause.Hole{Term: at, Hint: "x"}),
			"csdfbuiltin.Let($x' > $x, $x', csdfbuiltin.Index($m', $k), $x, csdfbuiltin.Index($m, $k))",
		},
		"a hint that would capture a free hole of the atom, renamed": {
			atom(clause.Hole{Term: at, Hint: "x"}, clause.Text(" > "), clause.Hole{Term: x}),
			"csdfbuiltin.Let($x2 > $x, $x2, csdfbuiltin.Index($m, $k))",
		},
		"one hint of two terms, the second renamed": {
			atom(clause.Hole{Term: at, Hint: "x"}, clause.Text(" > "), clause.Hole{Term: clause.Index{Map: m, Key: x}, Hint: "x"}),
			"csdfbuiltin.Let($x > $x2, $x, csdfbuiltin.Index($m, $k), $x2, csdfbuiltin.Index($m, $x))",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := rendering.WriteClause(gomarkers.Glue{}, tt.f, core.RolePost)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			text, err := clause.Print(got)
			if err != nil {
				t.Fatal(err)
			}
			if text != tt.want {
				t.Errorf("want %s, got %s", tt.want, text)
			}
		})
	}
}

func TestWriteClauseWritesTheBinderOfAnExistsAsABoundHoleFreshAgainstTheWordsOfItsBody(t *testing.T) {
	x := clause.Free{Name: "x", Primed: true}
	exists := func(parts ...clause.Part) clause.And {
		return clause.And{Conjuncts: []clause.Formula{clause.Exists{Hint: "k", Type: "Nat", Body: clause.And{Conjuncts: []clause.Formula{clause.Atom{Parts: parts}}}}}}
	}
	tests := map[string]struct {
		f    clause.And
		want string
	}{
		"a binder of its hint (representative value)": {
			exists(clause.Hole{Term: x}, clause.Text(" == "), clause.Hole{Term: clause.Bound{Index: 0}}),
			`csdfbuiltin.Exists("Nat", ?k, $x' == ?k)`,
		},
		"a binder whose hint the body's text writes as ?k, renamed": {
			exists(clause.Hole{Term: x}, clause.Text(` == len("?k") + `), clause.Hole{Term: clause.Bound{Index: 0}}),
			`csdfbuiltin.Exists("Nat", ?k2, $x' == len("?k") + ?k2)`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := rendering.WriteClause(gomarkers.Glue{}, tt.f, core.RolePost)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			text, err := clause.Print(got)
			if err != nil {
				t.Fatal(err)
			}
			if text != tt.want {
				t.Errorf("want %s, got %s", tt.want, text)
			}
		})
	}
}

// forgetfulGlue is the Go glue, but lifts every atom after its first as
// an atom of its language, binding nothing: a glue that binds otherwise
// once only the bound holes are cut.
type forgetfulGlue struct {
	gomarkers.Glue
	lifts *int
}

func (g forgetfulGlue) Lift(w clause.AtomWire, role core.Role, version string) (rendering.Form, bool, error) {
	*g.lifts++
	if *g.lifts > 1 {
		return rendering.Form{"atom": map[string]any{"text": []any{"x"}, "holes": []any{}, "primed": []any{}}}, true, nil
	}
	return g.Glue.Lift(w, role, version)
}

func TestLiftWithRefusesAGlueBindingOtherwiseOnceOnlyTheBoundHolesAreCut(t *testing.T) {
	// Setup
	f, err := step2test.Clause(`csdfbuiltin.Exists("Nat", ?j, csdfbuiltin.Eq($n', ?j))`)
	if err != nil {
		t.Fatal(err)
	}
	g := forgetfulGlue{lifts: new(int)}

	// Execute
	_, err = rendering.LiftWith(g)(f, core.RolePost, &core.Language{Name: "go", Version: gomarkers.Markers})

	// Assert
	if err == nil || !strings.Contains(err.Error(), "the glue is wrong") {
		t.Errorf("got %v, want the glue called wrong", err)
	}
}
