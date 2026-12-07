package irname_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/obligation"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/irname"
)

func TestPredNameNamesEachArityOfAFrameApart(t *testing.T) {
	testCases := map[string]struct {
		Name  string
		Arity int
		Want  string
	}{
		"a frame of no key":   {obligation.PredFrame, 2, "csdf_frame0"},
		"a frame of one key":  {obligation.PredFrame, 3, "csdf_frame1"},
		"a frame of two keys": {obligation.PredFrame, 4, "csdf_frame2"},
		"another builtin":     {obligation.PredIn, 2, "csdf_in"},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			if got := irname.PredName(tc.Name, tc.Arity); got != tc.Want {
				t.Errorf("PredName = %q, want %q", got, tc.Want)
			}
		})
	}
}

// TestTheIdentifiersOfTwoKindsNeverMeet spells names that look alike in
// every kind, and requires each identifier to stand for one name of one kind.
func TestTheIdentifiersOfTwoKindsNeverMeet(t *testing.T) {
	// Setup
	names := []string{"x", "state_x", "fn_x", "csdf_state_x", "atom_x", "type_x", "field_x", "v_x", "x'", "csdf_in", "csdf_index"}
	kinds := map[string]func(string) string{
		"atom":     irname.AtomName,
		"type":     irname.TypeName,
		"field":    irname.FieldName,
		"function": irname.FunctionName,
		"variable": irname.VarName,
		"state":    func(s string) string { return irname.FunctionName(obligation.StatePrefix + "." + s) },
		"family":   func(s string) string { return irname.FunctionName(obligation.StatePrefix + "m." + s) },
	}
	builtins := []string{irname.IndexSymbol, obligation.PredIn, obligation.PredEmpty, obligation.PredUpdate, obligation.PredAt, "csdf_frame1", irname.LemmaName(1)}
	seen := map[string]string{}
	for _, b := range builtins {
		seen[b] = "builtin " + b
	}

	// Execute and assert
	for kind, spell := range kinds {
		for _, name := range names {
			id := spell(name)
			if prev, ok := seen[id]; ok {
				t.Errorf("%s %q and %s are both %s", kind, name, prev, id)
			}
			seen[id] = kind + " " + name
		}
	}
}

// TestTheSkeletonsNamesAreUnderTheCsdfPrefix holds every name of the
// skeleton to the prefix csdf_, so that no name a user's definitions give
// meets one (docs/GLUE_COMMANDS.md, Proof definitions).
func TestTheSkeletonsNamesAreUnderTheCsdfPrefix(t *testing.T) {
	testCases := map[string]struct {
		Name func(string) string
		Arg  string
		Want string
	}{
		"an atom":    {irname.AtomName, "x", "csdf_atom_x"},
		"a function": {irname.FunctionName, "x", "csdf_fn_x"},
		"a state":    {irname.FunctionName, obligation.StateConstant("m", "x"), "csdf_state_m_u2eux"},
		"a field":    {irname.FieldName, "x", "csdf_field_x"},
		"a type":     {irname.TypeName, "x", "csdf_type_x"},
		"a variable": {irname.VarName, "x", "csdf_v_x"},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := tc.Name(tc.Arg)

			// Assert
			if got != tc.Want {
				t.Errorf("got %q, want %q", got, tc.Want)
			}
		})
	}
}
