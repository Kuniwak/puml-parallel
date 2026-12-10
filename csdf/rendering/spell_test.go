package rendering_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
)

func TestSpellWithWritesEachConjunctBackAsItsGlueSpellsIt(t *testing.T) {
	tests := map[string]struct {
		lifted string
		want   []string
	}{
		"an atom, as it is":       {lifted: "$n' == $n + 1", want: []string{"$n' == $n + 1"}},
		"a construct, its marker": {lifted: "@eq(m', m)", want: []string{"csdfbuiltin.Eq($m', $m)"}},
		"each conjunct of an and, nested ones in their place": {
			lifted: "$n < 2 ∧ @eq(m', m)",
			want:   []string{"$n < 2", "csdfbuiltin.Eq($m', $m)"},
		},
		"an exists, whole": {
			lifted: "@exists(v : Nat) (@in(v, s) ∧ $n' == $v)",
			want:   []string{`csdfbuiltin.Exists("Nat", ?v, csdfbuiltin.In(?v, $s) && $n' == ?v)`},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			f, err := step2test.Clause(tt.lifted)
			if err != nil {
				t.Fatal(err)
			}
			l := gomarkers.Glue{}.Language()

			// Execute
			got, err := rendering.SpellWith(gomarkers.Glue{})(f, core.RolePost, &l)

			// Assert
			if err != nil {
				t.Fatalf("SpellWith() error = %v", err)
			}
			var texts []string
			for _, c := range got.Conjuncts {
				text, err := clause.Print(clause.And{Conjuncts: []clause.Formula{c}})
				if err != nil {
					t.Fatal(err)
				}
				texts = append(texts, text)
			}
			if strings.Join(texts, "\n") != strings.Join(tt.want, "\n") {
				t.Errorf("SpellWith() = %q, want %q", texts, tt.want)
			}
		})
	}
}

func TestSpellWithRefusesALanguageOrAVersionOtherThanItsGlues(t *testing.T) {
	tests := map[string]*core.Language{
		"another language": {Name: "python", Version: gomarkers.Markers},
		"another version":  {Name: gomarkers.Language, Version: "1"},
	}
	for name, recorded := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			f, err := step2test.Clause("@eq(m', m)")
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			_, err = rendering.SpellWith(gomarkers.Glue{})(f, core.RolePost, recorded)

			// Assert
			if err == nil || !strings.Contains(err.Error(), recorded.Name) {
				t.Errorf("want an error naming %s, got %v", recorded.Name, err)
			}
		})
	}
}

func TestSpellWithWritesALetBackAsALet(t *testing.T) {
	// Setup
	written := "csdfbuiltin.Let($x > 0, $x, csdfbuiltin.Index($m, $k))"
	f, err := clause.Parse(written)
	if err != nil {
		t.Fatal(err)
	}
	l := gomarkers.Glue{}.Language()
	lifted, err := rendering.LiftWith(gomarkers.Glue{})(f, core.RoleGuard, &l)
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := rendering.SpellWith(gomarkers.Glue{})(lifted.Clause, core.RoleGuard, &l)

	// Assert
	if err != nil {
		t.Fatalf("SpellWith() error = %v", err)
	}
	text, err := clause.Print(got)
	if err != nil {
		t.Fatal(err)
	}
	if text != written {
		t.Errorf("SpellWith() = %q, want %q", text, written)
	}
}
