package inprocess

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/explore"
)

// Walk walks diagram, as csdfpromote -format json prints it, with the side
// atoms and module answer by, in this process (explore.Run).
func Walk(diagram []byte, atoms Atoms, module checks.Module, opts explore.Options) (*explore.Result, error) {
	m, err := explore.Load(diagram)
	if err != nil {
		return nil, fmt.Errorf("inprocess.Walk: %w", err)
	}
	c, err := module.Glue()
	if err != nil {
		return nil, fmt.Errorf("inprocess.Walk: the checks module: %w", err)
	}
	// The functions of the definitions read TYPES by spec.TypeValues.
	if err := useTypes(module, c.Types); err != nil {
		return nil, fmt.Errorf("inprocess.Walk: %w", err)
	}
	r, err := explore.Run(m, c, explore.Cached(New(atoms, module)), opts)
	if err != nil {
		return nil, fmt.Errorf("inprocess.Walk: %w", err)
	}
	return r, nil
}
