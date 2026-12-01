package spec

import (
	"errors"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/value"
)

// prios gives the type Prio and raises a KeyError of any other.
func prios(name string) (*value.Value, *Error) {
	if name == "Prio" {
		return Tup(Int(0), Int(1)), nil
	}
	return nil, &Error{Kind: KeyError, Msg: name + " is no type of TYPES"}
}

// givenTypes gives the test the types t, as UseTypes gives a process its
// types, and takes them back after it.
func givenTypes(t *testing.T, ty Types) {
	t.Helper()
	typesMu.Lock()
	before, beforeListed := types, listed
	types, listed = ty, map[string]*value.Value{}
	typesMu.Unlock()
	t.Cleanup(func() {
		typesMu.Lock()
		types, listed = before, beforeListed
		typesMu.Unlock()
	})
}

func TestTypeValuesIsTheValuesOfATypeOfTheTypesGiven(t *testing.T) {
	// Setup
	givenTypes(t, prios)

	// Execute
	got := TypeValues("Prio")

	// Assert
	if !value.Equal(got, Tup(Int(0), Int(1))) {
		t.Errorf("TypeValues(Prio) = %v, want (0, 1)", got)
	}
}

func TestTypeValuesRaisesWhatItCannotGive(t *testing.T) {
	tests := map[string]struct {
		given Types
		kind  Kind
	}{
		"a type the types given have not": {given: prios, kind: KeyError},
		"no types given":                  {given: nil, kind: ValueError},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			givenTypes(t, tc.given)

			// Execute
			err := raised(func() { TypeValues("Lane") })

			// Assert
			if !IsKind(err, tc.kind) || !strings.Contains(err.Error(), "Lane") {
				t.Errorf("TypeValues(Lane) raised %v, want a %v naming Lane", err, tc.kind)
			}
		})
	}
}

func TestUseTypesGivesTheTypesOncePerProcess(t *testing.T) {
	// Setup
	givenTypes(t, nil)
	first := UseTypes(prios)

	// Execute
	second := UseTypes(prios)

	// Assert
	if first != nil || !errors.Is(second, ErrTypesGiven) {
		t.Errorf("UseTypes, UseTypes = %v, %v, want nil, ErrTypesGiven", first, second)
	}
}

func TestTypeValuesListsATypeOnceWhenFirstAskedForAndNoneOnUseTypes(t *testing.T) {
	// Setup
	givenTypes(t, nil)
	asked := map[string]int{}
	counting := func(name string) (*value.Value, *Error) {
		asked[name]++
		return prios(name)
	}
	if err := UseTypes(counting); err != nil {
		t.Fatal(err)
	}
	onUse := len(asked)

	// Execute
	TypeValues("Prio")
	TypeValues("Prio")

	// Assert
	if onUse != 0 || asked["Prio"] != 1 {
		t.Errorf("types listed %d on UseTypes and Prio %d times, want 0 and 1", onUse, asked["Prio"])
	}
}
