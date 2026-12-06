package inprocess

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
)

// Model is the model of diagram, as csdfpromote -format json prints it,
// with the side atoms and module answer by, in this process
// (explore.Adapt), and the parts the checks module needs of it: what an
// emitted model gives its driver (docs/GLUE_COMMANDS.md, Emitted models).
func Model(diagram []byte, atoms Atoms, module checks.Module) (model.Model, model.Needs, error) {
	m, err := load(diagram)
	if err != nil {
		return nil, model.Needs{}, fmt.Errorf("inprocess.Model: %w", err)
	}
	c, side, err := prepared(atoms, module)
	if err != nil {
		return nil, model.Needs{}, fmt.Errorf("inprocess.Model: %w", err)
	}
	a, err := explore.AdaptOpen(m, c, func() explore.Side { return explore.Cached(side) })
	if err != nil {
		return nil, model.Needs{}, fmt.Errorf("inprocess.Model: %w", err)
	}
	return a, explore.Needs(c), nil
}
