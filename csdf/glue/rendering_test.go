package glue_test

import (
	"io"
	"testing"

	bmcgluetest "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
)

func TestRenderingLiftsWhatItRendersWithItsLiteralsAsTheyWere(t *testing.T) {
	forms := map[string]rendering.Form{
		"a scalar": {"eq": []any{map[string]any{"arg": 0}, map[string]any{"value": 4}}},
		"a tuple":  {"in": []any{map[string]any{"value": []any{"a", 1}}, map[string]any{"arg": 0}}},
		"a map":    {"eq": []any{map[string]any{"arg": 0}, map[string]any{"value": map[string]any{"k": true}}}},
		"an ∃":     {"exists": map[string]any{"type": "Job", "bound": 1, "body": map[string]any{"in": []any{map[string]any{"arg": 1}, map[string]any{"arg": 0}}}}},
	}
	for name, form := range forms {
		t.Run(name, func(t *testing.T) {
			// Setup
			c, err := glue.Start(bmcgluetest.PythonGlue(t))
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
			same, err := rendering.Equal(form, got)
			if err != nil {
				t.Fatal(err)
			}
			if !same {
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
	c, err := glue.StartCommandLine(`sh -c 'read line; echo "{\"protocol\": 3, \"language\": \"plain\"}"; cat > /dev/null'`, io.Discard)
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
