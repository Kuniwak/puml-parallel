package animation

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/google/go-cmp/cmp"
)

func TestSpellConjunctShouldRefuseABuiltinItCannotPhrase(t *testing.T) {
	tests := map[string]struct {
		words   Phrases
		b       clause.Builtin
		wantErr string
	}{
		"an unknown builtin": {
			words:   Phrases{Builtins: map[clause.Op]string{"bogus": "%[1]s is bogus"}},
			b:       clause.Builtin{Op: "bogus", Args: []clause.Term{free("k", false)}},
			wantErr: "@bogus",
		},
		"@inputs of more inputs than terms": {
			words:   English,
			b:       clause.Builtin{Op: clause.OpInputs, Function: "Jobs", Inputs: 2, Args: []clause.Term{free("n", false)}},
			wantErr: "@inputs of Jobs takes 2 inputs of 1 terms",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup: the builtin is the whole input.

			// Execute
			_, err := spellConjunct(tt.b, tt.words, Plain)

			// Assert
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("spellConjunct() error = %v, want one containing %q", err, tt.wantErr)
			}

			// Teardown: no resources to release.
		})
	}
}

func free(name string, primed bool) clause.Term { return clause.Free{Name: name, Primed: primed} }

func TestSpellTextShouldSpellEachConjunct(t *testing.T) {
	m, m2, k, v := free("m", false), free("m", true), free("k", false), free("v", false)
	// ∃ n : T. n' = n ∧ n ≠ n₀, whose hint n clashes with the free n
	exists := clause.Exists{Hint: "n", Type: "T", Body: clause.And{Conjuncts: []clause.Formula{
		clause.Builtin{Op: clause.OpEq, Args: []clause.Term{free("n", true), clause.Bound{Index: 0}}},
		clause.Builtin{Op: clause.OpNe, Args: []clause.Term{clause.Bound{Index: 0}, free("n", false)}},
	}}}
	hole := clause.Atom{Parts: []clause.Part{
		clause.Hole{Term: clause.Field{Of: clause.Index{Map: m2, Key: k}, Name: "x"}},
		clause.Text(" が 0"),
	}}
	inputs := clause.Builtin{Op: clause.OpInputs, Function: "Jobs", Inputs: 2, Args: []clause.Term{free("n", false), m, free("job", false), free("prio", false)}}
	tests := map[string]struct {
		words Phrases
		f     clause.Formula
		want  string
	}{
		"exists named apart from a variable of the diagram": {English, clause.Exists{Hint: "cash", Type: "T", Body: clause.And{Conjuncts: []clause.Formula{
			clause.Builtin{Op: clause.OpEq, Args: []clause.Term{free("n", true), clause.Bound{Index: 0}}},
		}}}, "for some cash2 of T, n' is cash2"},
		"ne in English": {English, clause.Builtin{Op: clause.OpNe, Args: []clause.Term{k, v}}, "k is not v"},
		// A CSDF-INPUTS line adds @inputs to the guard of each edge of its
		// channel (docs/NEXT_STATE_FUNCTIONS.md).
		"inputs in English":           {English, inputs, "(job, prio) is among the values of Jobs(n, m)"},
		"inputs in Japanese":          {Japanese, inputs, "(job, prio) は Jobs(n, m) の返す値のどれか"},
		"inputs of one field":         {English, clause.Builtin{Op: clause.OpInputs, Function: "Jobs", Inputs: 1, Args: []clause.Term{free("n", false), free("job", false)}}, "job is among the values of Jobs(n)"},
		"ne in Japanese":              {Japanese, clause.Builtin{Op: clause.OpNe, Args: []clause.Term{k, v}}, "k は v でない"},
		"eq in English":               {English, clause.Builtin{Op: clause.OpEq, Args: []clause.Term{k, v}}, "k is v"},
		"eq in Japanese":              {Japanese, clause.Builtin{Op: clause.OpEq, Args: []clause.Term{k, v}}, "k は v"},
		"in in English":               {English, clause.Builtin{Op: clause.OpIn, Args: []clause.Term{k, m}}, "m has k"},
		"in in Japanese":              {Japanese, clause.Builtin{Op: clause.OpIn, Args: []clause.Term{k, m}}, "m に k がある"},
		"notin in English":            {English, clause.Builtin{Op: clause.OpNotIn, Args: []clause.Term{k, m}}, "m has no k"},
		"notin in Japanese":           {Japanese, clause.Builtin{Op: clause.OpNotIn, Args: []clause.Term{k, m}}, "m に k がない"},
		"empty in English":            {English, clause.Builtin{Op: clause.OpEmpty, Args: []clause.Term{m}}, "m is empty"},
		"empty in Japanese":           {Japanese, clause.Builtin{Op: clause.OpEmpty, Args: []clause.Term{m}}, "m は空"},
		"update in English":           {English, clause.Builtin{Op: clause.OpUpdate, Args: []clause.Term{m2, m, k, v}}, "m' is m with k set to v"},
		"update in Japanese":          {Japanese, clause.Builtin{Op: clause.OpUpdate, Args: []clause.Term{m2, m, k, v}}, "m' は m の k を v にしたもの"},
		"frame in English":            {English, clause.Builtin{Op: clause.OpFrame, Args: []clause.Term{m2, m, k, v}}, "m' is m except at k, v"},
		"frame in Japanese":           {Japanese, clause.Builtin{Op: clause.OpFrame, Args: []clause.Term{m2, m, k, v}}, "m' は k・v のほか m と同じ"},
		"frame of no key in English":  {English, clause.Builtin{Op: clause.OpFrame, Args: []clause.Term{m2, m}}, "m' is m"},
		"frame of no key in Japanese": {Japanese, clause.Builtin{Op: clause.OpFrame, Args: []clause.Term{m2, m}}, "m' は m"},
		"at in English":               {English, clause.Builtin{Op: clause.OpAt, Args: []clause.Term{k}, States: []string{"A", "B"}}, "k is at A, B"},
		"at in Japanese":              {Japanese, clause.Builtin{Op: clause.OpAt, Args: []clause.Term{k}, States: []string{"A", "B"}}, "k は A・B にある"},
		"exists in English":           {English, exists, "for some n2 of T, (n' is n2 and n2 is not n)"},
		"exists in Japanese":          {Japanese, exists, "ある T の n2 について (n' は n2 かつ n2 は n でない)"},
		"exists of one conjunct": {English, clause.Exists{Hint: "x", Type: "T", Body: clause.And{Conjuncts: []clause.Formula{
			clause.Builtin{Op: clause.OpEq, Args: []clause.Term{free("n", true), clause.Bound{Index: 0}}},
		}}}, "for some x of T, n' is x"},
		"a hole without braces": {Japanese, hole, "$m'[k].x が 0"},
		// A $name hole ends where its name ends (docs/SYNTAX.md): what follows
		// is the atom's language, so it is written on.
		"a hole before the atom's . [ or (": {English, clause.Atom{Parts: []clause.Part{clause.Hole{Term: m}, clause.Text(".x and [k]")}}, "$m.x and [k]"},
		"a hole before an index":            {English, clause.Atom{Parts: []clause.Part{clause.Hole{Term: m}, clause.Text("['k'] == 0")}}, "$m['k'] == 0"},
		"a hole before a name going on":     {English, clause.Atom{Parts: []clause.Part{clause.Hole{Term: m}, clause.Text("x is 0")}}, "$m x is 0"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := SpellText(clause.And{Conjuncts: []clause.Formula{tt.f}}, tt.words, map[string]bool{"cash": true})

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("SpellText() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSpellTextShouldJoinTheConjunctsInTheLanguage(t *testing.T) {
	tests := map[string]struct {
		c    clause.And
		want string
	}{
		"no conjunct": {clause.And{}, "(none)"},
		"two conjuncts, one nested": {clause.And{Conjuncts: []clause.Formula{
			clause.Builtin{Op: clause.OpNe, Args: []clause.Term{free("k", false), free("v", false)}},
			clause.And{Conjuncts: []clause.Formula{clause.Builtin{Op: clause.OpEmpty, Args: []clause.Term{free("m", false)}}}},
		}}, "k は v でない かつ m は空"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := SpellText(tt.c, Japanese, nil)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("SpellText() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSpellConjunctsShouldGiveTheHeadOfAnExistsAndItsBodysConjuncts(t *testing.T) {
	// Setup: n ≠ k ∧ ∃ x : T. (n' = x ∧ ∃ y : U. y ≠ x)
	inner := clause.Exists{Hint: "y", Type: "U", Body: clause.And{Conjuncts: []clause.Formula{
		clause.Builtin{Op: clause.OpNe, Args: []clause.Term{clause.Bound{Index: 0}, clause.Bound{Index: 1}}},
	}}}
	c := clause.And{Conjuncts: []clause.Formula{
		clause.Builtin{Op: clause.OpNe, Args: []clause.Term{free("n", false), free("k", false)}},
		clause.Exists{Hint: "x", Type: "T", Body: clause.And{Conjuncts: []clause.Formula{
			clause.Builtin{Op: clause.OpEq, Args: []clause.Term{free("n", true), clause.Bound{Index: 0}}},
			inner,
		}}},
	}}

	// Execute
	got, err := SpellConjuncts(c, Japanese, nil)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := []Conjunct{
		{Text: "n は k でない"},
		{Text: "ある T の x について (n' は x かつ ある U の y について y は x でない)", Exists: "ある T の x について", Body: []Conjunct{
			{Text: "n' は x"},
			{Text: "ある U の y について y は x でない", Exists: "ある U の y について", Body: []Conjunct{{Text: "y は x でない"}}},
		}},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("SpellConjuncts() mismatch (-want +got):\n%s", diff)
	}
}
