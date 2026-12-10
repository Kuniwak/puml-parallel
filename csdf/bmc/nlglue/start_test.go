package nlglue_test

import (
	"slices"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/nlglue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/forms"
	"github.com/Kuniwak/puml-parallel/v14/csdf/forms/formstest"
)

func TestStartIsAGlueOfThisProcessRenderingAndLiftingItsLanguage(t *testing.T) {
	// Setup
	c, err := nlglue.Start("en")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	r, err := c.Rendering()
	if err != nil {
		t.Fatal(err)
	}
	form := forms.Form{"empty": []any{map[string]any{"arg": 0}}}

	// Execute
	atom, err := r.Render(form, core.RoleGuard, []bool{false})
	if err != nil {
		t.Fatal(err)
	}
	lifted, ok, err := r.Lift(atom, core.RoleGuard, nlglue.Markers)

	// Assert
	if r.Language() != (core.Language{Name: "en", Version: "2"}) || !slices.Equal(atom.Text, []string{"{|", " is empty|}"}) {
		t.Errorf("rendered %+v in %v; want {|$0 is empty|} in en 2", atom, r.Language())
	}
	if err != nil || !ok || !formstest.Same(t, lifted.Form, form) {
		t.Errorf("lifted %v, %t, %v; want %v", lifted, ok, err, form)
	}
}

func TestNewRefusesALanguageOfNoGlue(t *testing.T) {
	// Execute
	_, err := nlglue.New("fr")

	// Assert
	if err == nil {
		t.Error("got no error; want one naming the languages")
	}
}
