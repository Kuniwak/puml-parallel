package target_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v11/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v11/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v11/csdf/obligationir/target"
	"github.com/google/go-cmp/cmp"
)

// defineSrc reads an atom, a function and a type.
const defineSrc = "@startuml\nstate \"s\" as s\ns : n ; Nat\n[*] --> s : @eq(n', 0)\ns --> s : tau ; $n > 0 ; @eq(n', next(n))\n@enduml\n"

// spy is a definer that records the requests and answers the atom with
// its text, the holes replaced by params, and anything else with null.
type spy struct{ requests []glue.DefineRequest }

func (s *spy) define(r glue.DefineRequest) (*string, error) {
	s.requests = append(s.requests, r)
	if r.Atom == nil {
		return nil, nil
	}
	text := r.Atom.Text[0]
	for i, h := range r.Atom.Holes {
		text += r.Params[h] + r.Atom.Text[i+1]
	}
	return &text, nil
}

func TestCompileAsksTheDefinerOfEachConstantOfTheEnvironment(t *testing.T) {
	// Setup
	var s spy
	var sb strings.Builder

	// Execute
	err := target.CompileDiagram(&sb, read(t, defineSrc), target.NameIsabelle, s.define)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := []glue.DefineRequest{
		{Target: "isabelle", Atom: &clause.AtomWire{Text: []string{"", " > 0"}, Holes: []int{0}, Primed: []bool{false}}, Name: "atom__u24u__0_u20u_u3eu_u20u0", Params: []string{"p1"}},
		{Target: "isabelle", Function: "next", Name: "fn_next", Params: []string{"p1"}},
		{Target: "isabelle", Type: "Nat", Name: "type_Nat", Params: []string{"p1"}},
	}
	if diff := cmp.Diff(want, s.requests); diff != "" {
		t.Errorf("requests mismatch (-want +got):\n%s", diff)
	}
	for _, said := range []string{
		"definition atom__u24u__0_u20u_u3eu_u20u0 :: \"val \\<Rightarrow> bool\"\n  where \"atom__u24u__0_u20u_u3eu_u20u0 p1 \\<equiv> p1 > 0\"\n",
		"consts type_Nat :: \"val \\<Rightarrow> bool\"\n",
	} {
		if !strings.Contains(sb.String(), said) {
			t.Errorf("want %q in\n%s", said, sb.String())
		}
	}
}

func TestCompileFailsWhenTheDefinerFails(t *testing.T) {
	// Setup
	failing := func(glue.DefineRequest) (*string, error) { return nil, errFailed }
	var sb strings.Builder

	// Execute
	err := target.CompileDiagram(&sb, read(t, defineSrc), target.NameLean, failing)

	// Assert
	if err == nil || !strings.Contains(err.Error(), errFailed.Error()) {
		t.Errorf("want the definer's error, got %v", err)
	}
	if sb.Len() != 0 {
		t.Errorf("want nothing written, got %q", sb.String())
	}
}

func TestCompileToIRJSONAsksNoDefiner(t *testing.T) {
	// Setup
	var s spy
	var sb strings.Builder

	// Execute
	err := target.CompileDiagram(&sb, read(t, defineSrc), target.NameIRJSON, s.define)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if len(s.requests) != 0 {
		t.Errorf("want no request, got %v", s.requests)
	}
}

var errFailed = errors.New("the definer failed")
