package inprocess

import (
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

// Walk walks diagram, as csdfpromote -format json prints it, with the side
// atoms and the tables of module answer by, in this process (explore.Run).
func Walk(source io.Reader, atoms Atoms, module Module, opts explore.Options) (*report.Result, error) {
	diagram, err := io.ReadAll(source)
	if err != nil {
		return nil, fmt.Errorf("inprocess.Walk: %w", err)
	}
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

// Prepared is the Side of atoms and module: what a process answering the
// requests of evaluation (Serve) answers by.
func Prepared(atoms Atoms, module checks.Module) (*Side, error) {
	_, side, err := prepared(atoms, module)
	if err != nil {
		return nil, fmt.Errorf("inprocess.Prepared: %w", err)
	}
	return side, nil
}

// prepared is what module gives a walk, and the Side of atoms and module.
func prepared(atoms Atoms, module checks.Module) (glue.Checks, *Side, error) {
	c, err := module.Glue()
	if err != nil {
		return glue.Checks{}, nil, fmt.Errorf("the checks module: %w", err)
	}
	return c, New(atoms, module), nil
}
