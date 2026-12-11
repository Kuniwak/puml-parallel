package rendering_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/golang/markers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
)

// A next-state term reads back with its local states and its body the
// plain atom it wraps; the apply that atom is is the reader's to rebuild.
func TestLiftDiagramReadsANextStateTermWithItsLocalStates(t *testing.T) {
	step := clause.Atom{Parts: []clause.Part{clause.Text("Step("), clause.Hole{Term: clause.Free{Name: "n"}}, clause.Text(")")}}
	cs, k := clause.Free{Name: "n", Primed: true}, clause.Free{Name: "n"}
	cases := map[string]struct {
		text string
		want clause.Promote
	}{
		"a promote": {text: `csdfbuiltin.Promote($n', $n, "a", "b", Step($n))`,
			want: clause.Promote{Op: clause.OpPromote, Body: clause.And{Conjuncts: []clause.Formula{step}}, Map: cs, Key: k, Source: "a", Target: "b"}},
		"a create": {text: `csdfbuiltin.Create($n', $n, "b", Step($n))`,
			want: clause.Promote{Op: clause.OpCreate, Body: clause.And{Conjuncts: []clause.Formula{step}}, Map: cs, Key: k, Target: "b"}},
		"a remove": {text: `csdfbuiltin.Remove($n', $n, "a")`,
			want: clause.Promote{Op: clause.OpRemove, Map: cs, Key: k, Source: "a"}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := liftedEdgePost(t, c.text)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			want := clause.And{Conjuncts: []clause.Formula{c.want}}
			if !clause.AlphaEqual(want, got.Edges[0].Post) {
				t.Errorf("want %#v, got %#v", want, got.Edges[0].Post)
			}
		})
	}
}

// A next-state term is spelled as its glue's marker with its local states,
// its body the plain atom of the apply it wraps.
func TestSpellWithWritesANextStateTermAsItsMarker(t *testing.T) {
	step := clause.Atom{Parts: []clause.Part{clause.Text("Step("), clause.Hole{Term: clause.Free{Name: "n"}}, clause.Text(")")}}
	body := clause.And{Conjuncts: []clause.Formula{clause.Apply{Post: step, Out: []clause.Output{{Var: clause.Free{Name: "n", Primed: true}, Key: "n"}}}}}
	cs, k := clause.Free{Name: "cs", Primed: true}, clause.Free{Name: "k"}
	cases := map[string]struct {
		term clause.Promote
		want string
	}{
		"a promote": {term: clause.Promote{Op: clause.OpPromote, Body: body, Map: cs, Key: k, Source: "a", Target: "b", Locals: []string{"n"}},
			want: `csdfbuiltin.Promote($cs', $k, "a", "b", Step($n))`},
		"a create": {term: clause.Promote{Op: clause.OpCreate, Body: body, Map: cs, Key: k, Target: "b", Locals: []string{"n"}},
			want: `csdfbuiltin.Create($cs', $k, "b", Step($n))`},
		"a remove": {term: clause.Promote{Op: clause.OpRemove, Map: cs, Key: k, Source: "a"},
			want: `csdfbuiltin.Remove($cs', $k, "a")`},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			l := markers.Glue{}.Language()

			// Execute
			got, err := rendering.SpellWith(markers.Glue{})(clause.And{Conjuncts: []clause.Formula{c.term}}, core.RolePost, &l)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			text, err := clause.Print(got)
			if err != nil {
				t.Fatal(err)
			}
			if text != c.want {
				t.Errorf("SpellWith() = %q, want %q", text, c.want)
			}
		})
	}
}
