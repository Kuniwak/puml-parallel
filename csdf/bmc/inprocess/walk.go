package inprocess

import (
	"fmt"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

// Walk walks diagram, as csdfpromote -format json prints it, with the side
// atoms and the tables of module answer by, in this process (explore.Run).
func Walk(diagram []byte, atoms Atoms, module Module, opts explore.Options) (*report.Result, error) {
	m, err := load(diagram)
	if err != nil {
		return nil, fmt.Errorf("inprocess.Walk: %w", err)
	}
	c, side, err := prepared(atoms, module.Checks)
	if err != nil {
		return nil, fmt.Errorf("inprocess.Walk: %w", err)
	}
	r, err := explore.Run(m, c, explore.Cached(side), opts)
	if err != nil {
		return nil, fmt.Errorf("inprocess.Walk: %w", err)
	}
	return r, nil
}

// Prepared is the Side of atoms and module, the types of module given to
// spec.TypeValues, which the functions of the definitions read: what a
// process answering the requests of evaluation (Serve) answers by.
func Prepared(atoms Atoms, module checks.Module) (*Side, error) {
	_, side, err := prepared(atoms, module)
	if err != nil {
		return nil, fmt.Errorf("inprocess.Prepared: %w", err)
	}
	return side, nil
}

// prepared is what module gives a walk, and the Side of atoms and module,
// the types of module given to spec.TypeValues.
func prepared(atoms Atoms, module checks.Module) (glue.Checks, *Side, error) {
	c, err := module.Glue()
	if err != nil {
		return glue.Checks{}, nil, fmt.Errorf("the checks module: %w", err)
	}
	// The functions of the definitions read TYPES by spec.TypeValues.
	if err := useTypes(module, c.Types); err != nil {
		return glue.Checks{}, nil, err
	}
	return c, New(atoms, module), nil
}
