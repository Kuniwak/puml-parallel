package protocol_test

import (
	"io"
	"strings"
	"testing"

	bmcgluetest "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/forms"
	"github.com/Kuniwak/puml-parallel/v14/csdf/forms/formstest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
)

func TestRenderingLiftsWhatItRendersWithItsLiteralsAsTheyWere(t *testing.T) {
	cases := map[string]forms.Form{
		"a scalar": {"eq": []any{map[string]any{"arg": 0}, map[string]any{"value": 4}}},
		"a tuple":  {"in": []any{map[string]any{"value": []any{"a", 1}}, map[string]any{"arg": 0}}},
		"a map":    {"eq": []any{map[string]any{"arg": 0}, map[string]any{"value": map[string]any{"k": true}}}},
		"an ∃":     {"exists": map[string]any{"type": "Job", "bound": 1, "body": map[string]any{"in": []any{map[string]any{"arg": 1}, map[string]any{"arg": 0}}}}},
	}
	for name, form := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			c, err := protocol.Start(bmcgluetest.PythonGlue(t))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()
			r, err := c.Rendering()
			if err != nil {
				t.Fatal(err)
			}
			primed := []bool{false, false}
			atom, err := r.Render(form, core.RolePost, primed)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			got, ok, err := r.Lift(atom, core.RolePost, r.Language().Version)

			// Assert
			if err != nil || !ok {
				t.Fatalf("Lift(%v) = %v, %v", atom, ok, err)
			}
			if !formstest.Same(t, form, got.Form) {
				t.Errorf("rendered %v, lifted %v back", form, got)
			}
			if l := r.Language(); l != (core.Language{Name: "python", Version: "2"}) {
				t.Errorf("Language() = %v", l)
			}
		})
	}
}

func TestRenderingIsRefusedOfAGlueProvidingNone(t *testing.T) {
	// Setup
	c, err := protocol.StartCommandLine(`sh -c 'read line; echo "{\"protocol\": 3, \"language\": \"plain\"}"; cat > /dev/null'`, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	// Execute
	_, err = c.Rendering()

	// Assert
	if err == nil {
		t.Error("want an error")
	}
}

func TestRenderingAnswersALiftWithItsConjunctsEachLiftingBackToTheConjunctInItsPlace(t *testing.T) {
	// Setup
	c, err := protocol.Start(bmcgluetest.PythonGlue(t))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	r, err := c.Rendering()
	if err != nil {
		t.Fatal(err)
	}
	conjuncts := []forms.Form{
		{"eq": []any{map[string]any{"arg": 0}, map[string]any{"value": 4}}},
		{"empty": []any{map[string]any{"arg": 1}}},
	}
	atom, err := r.Render(forms.Form{"and": []any{conjuncts[0], conjuncts[1]}}, core.RolePost, []bool{true, false})
	if err != nil {
		t.Fatal(err)
	}
	lifted, ok, err := r.Lift(atom, core.RolePost, r.Language().Version)
	if err != nil || !ok {
		t.Fatalf("Lift(%v) = %v, %v", atom, ok, err)
	}

	// Execute
	var got []forms.Form
	for _, c := range lifted.Conjuncts {
		again, ok, err := r.Lift(c, core.RolePost, r.Language().Version)
		if err != nil || !ok {
			t.Fatalf("Lift(%v) = %v, %v", c, ok, err)
		}
		got = append(got, again.Form)
	}

	// Assert
	if len(got) != len(conjuncts) {
		t.Fatalf("got %d conjuncts %v, want %d", len(got), lifted.Conjuncts, len(conjuncts))
	}
	for i := range conjuncts {
		if !formstest.Same(t, conjuncts[i], got[i]) {
			t.Errorf("conjunct %d lifts back as %v, want %v", i, got[i], conjuncts[i])
		}
	}
}

func TestRenderingRefusesALiftAnsweredWithAFormAndNoConjuncts(t *testing.T) {
	// Setup
	hello := `{\"protocol\": 3, \"language\": \"plain\", \"markers\": \"1\", \"reads\": [\"1\"], \"provides\": [\"evaluation\", \"rendering\"], \"supports\": [\"lift\"]}`
	lifted := `{\"lifted\": {\"empty\": [{\"arg\": 0}]}}`
	c, err := protocol.StartCommandLine(`sh -c 'read line; echo "`+hello+`"; read line; echo "`+lifted+`"; cat > /dev/null'`, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	r, err := c.Rendering()
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	_, _, err = r.Lift(clause.AtomWire{Text: []string{"E(", ")"}, Holes: []int{0}, Primed: []bool{false}}, core.RoleGuard, "1")

	// Assert
	if err == nil || !strings.Contains(err.Error(), "no conjuncts") {
		t.Errorf("want an error saying the lift answered no conjuncts, got %v", err)
	}
}
