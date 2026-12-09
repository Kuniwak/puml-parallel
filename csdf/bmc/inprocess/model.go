package inprocess

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
)

// Model is the model of diagram, as csdfpromote -format json prints it,
// with the side atoms and module's checks answer by, its sources read for
// --symmetry when first asked (symmetryOf), in this process, of the
// identity given
// (explore.Adapt): what an emitted model gives its driver (docs/GLUE_COMMANDS.md, Emitted models).
func Model(diagram []byte, atoms Atoms, module Module, identity string) (model.Model, error) {
	m, err := load(diagram)
	if err != nil {
		return nil, fmt.Errorf("inprocess.Model: %w", err)
	}
	c, side, err := prepared(atoms, module.Checks)
	if err != nil {
		return nil, fmt.Errorf("inprocess.Model: %w", err)
	}
	a, err := explore.AdaptOpen(m, c, explore.CachedSides(side), identity, symmetryOf(module))
	if err != nil {
		return nil, fmt.Errorf("inprocess.Model: %w", err)
	}
	return a, nil
}

// symmetryOf is what symmetry reduction asks of module's Go, read when
// first asked (explore.Symmetric).
func symmetryOf(module Module) explore.Symmetric {
	return func() (*explore.Symmetry, error) {
		p, err := module.Parse()
		if err != nil {
			return nil, err
		}
		return p.Symmetry(), nil
	}
}
