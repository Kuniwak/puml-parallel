package spec

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/value"
)

// prios gives the type Prio and raises a KeyError of any other.
func prios(name string) (*value.Value, error) {
	if name == "Prio" {
		return Tup(Int(0), Int(1)), nil
	}
	return nil, &Error{Kind: KeyError, Msg: name + " is no type of TYPES"}
}

func TestTypeValuesIsTheValuesOfATypeOfTheTypesUsed(t *testing.T) {
	// Setup
	t.Cleanup(UseTypes(prios))

	// Execute
	got := TypeValues("Prio")

	// Assert
	if !value.Equal(got, Tup(Int(0), Int(1))) {
		t.Errorf("TypeValues(Prio) = %v, want (0, 1)", got)
	}
}

func TestTypeValuesRaisesWhatTheTypesUsedGiveOfAType(t *testing.T) {
	// Setup
	t.Cleanup(UseTypes(prios))

	// Execute
	err := raised(func() { TypeValues("Lane") })

	// Assert
	if !IsKind(err, KeyError) || !strings.Contains(err.Error(), "Lane is no type of TYPES") {
		t.Errorf("TypeValues(Lane) raised %v, want a KeyError naming Lane", err)
	}
}

func TestTypeValuesRaisesAValueErrorWhenNoTypesAreUsed(t *testing.T) {
	// Setup
	t.Cleanup(UseTypes(nil))

	// Execute
	err := raised(func() { TypeValues("Prio") })

	// Assert
	if !IsKind(err, ValueError) || !strings.Contains(err.Error(), "Prio") {
		t.Errorf("TypeValues(Prio) raised %v, want a ValueError naming Prio", err)
	}
}
