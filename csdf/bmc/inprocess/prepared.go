package inprocess

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
)

// Prepared is the Side of atoms and module: what a process answering the
// requests of evaluation (Serve) answers by.
func Prepared(atoms Atoms, module checks.Module) (*Side, error) {
	if _, err := module.Glue(); err != nil {
		return nil, fmt.Errorf("inprocess.Prepared: the checks module: %w", err)
	}
	return New(atoms, module), nil
}
