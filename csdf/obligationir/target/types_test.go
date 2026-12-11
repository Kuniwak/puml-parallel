package target_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
)

func TestDefineTypesDefinesATypeByItsValuesAndAsksTheRestOfTheDefiner(t *testing.T) {
	testCases := map[string]struct {
		Target target.Name
		Said   string
	}{
		"isabelle": {Target: target.NameIsabelle,
			Said: "definition csdf_type_Nat :: \"val \\<Rightarrow> bool\"\n  where \"csdf_type_Nat v \\<equiv> (v = ValInt 0) \\<or> (v = ValInt 1)\"\n"},
		"lean": {Target: target.NameLean,
			Said: "def csdf_type_Nat (v : Val) : Prop := (v = Val.ValInt 0) ∨ (v = Val.ValInt 1)\n"},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			var s spy
			var sb strings.Builder
			define := target.DefineTypes(map[string][]string{"Nat": {"0", "1"}, "Unread": {"2"}}, target.Ask{Define: s.define, AskDefs: target.NoDefs})

			// Execute
			err := target.CompileDiagram(to(&sb), step2test.MustRead(t, "test.puml", strings.NewReader(defineSrc)), tc.Target, define)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(sb.String(), tc.Said) {
				t.Errorf("want %q in\n%s", tc.Said, sb.String())
			}
			if slices.ContainsFunc(s.requests, func(r protocol.DefineRequest) bool { return r.Type != "" }) {
				t.Errorf("the definer was asked of a type the values define: %+v", s.requests)
			}
			if len(s.requests) != 2 {
				t.Errorf("want the atom and the function asked of the definer, got %+v", s.requests)
			}
		})
	}
}

func TestDefineTypesDefinesATypeOfNoValuesFalse(t *testing.T) {
	// Setup
	var sb strings.Builder
	define := target.DefineTypes(map[string][]string{"Nat": {}}, target.NoDefinitions)

	// Execute
	err := target.CompileDiagram(to(&sb), step2test.MustRead(t, "test.puml", strings.NewReader(defineSrc)), target.NameLean, define)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if want := "def csdf_type_Nat (v : Val) : Prop := False\n"; !strings.Contains(sb.String(), want) {
		t.Errorf("want %q in\n%s", want, sb.String())
	}
}
