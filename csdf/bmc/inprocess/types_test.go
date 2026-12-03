package inprocess

import (
	"errors"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

func prioModule(prios ...*value.Value) checks.Module {
	return checks.Module{Types: map[string]checks.Domain{"Prio": checks.Listed(prios...)}}
}

// use is useTypes of m, as Walk calls it.
func use(t *testing.T, m checks.Module) error {
	t.Helper()
	c, err := m.Glue()
	if err != nil {
		t.Fatal(err)
	}
	return useTypes(m, c.Types)
}

// The test walks one module, then the same again and another, in this
// process, which no other test of the package gives types.
func TestAProcessIsGivenTheTypesOfOneChecksModule(t *testing.T) {
	// Setup
	if err := use(t, prioModule(value.Int(0), value.Int(1))); err != nil {
		t.Fatal(err)
	}

	// Execute
	errAgain := use(t, prioModule(value.Int(0), value.Int(1)))
	errOther := use(t, prioModule(value.Int(0)))

	// Assert
	if errAgain != nil || !errors.Is(errOther, ErrAnotherModule) {
		t.Errorf("useTypes of the same module, of another = %v, %v; want nil, ErrAnotherModule", errAgain, errOther)
	}
	if got := spec.TypeValues("Prio"); !value.Equal(got, value.Tuple(value.Int(0), value.Int(1))) {
		t.Errorf("TypeValues(Prio) = %v, want the values of the first module", got)
	}
}
