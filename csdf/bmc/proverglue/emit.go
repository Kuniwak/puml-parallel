package proverglue

import (
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyprotocol"
	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyvalue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/proofmodel"
)

// emit answers the model of the diagram with the checks data
// (docs/PROOF_MODEL.md, What a proof glue receives) as proofmodel.Emit
// writes it, importing the glue's DEFS; what Emit refuses is an error
// answered.
func (g *Glue) emit(r *pyvalue.Object) (*pyvalue.Object, error) {
	diagram, err := pyprotocol.Field(r, "diagram")
	if err != nil {
		return nil, err
	}
	data, err := pyprotocol.Field(r, "checks")
	if err != nil {
		return nil, err
	}
	d, err := core.ReadDiagram(strings.NewReader(pyvalue.Dumps(diagram)))
	if err != nil {
		return pyvalue.Obj("error", err.Error()), nil
	}
	c, err := checks.ReadData(strings.NewReader(pyvalue.Dumps(data)))
	if err != nil {
		return pyvalue.Obj("error", err.Error()), nil
	}
	var defs []string
	for _, name := range slices.Sorted(maps.Keys(g.files)) {
		defs = append(defs, strings.TrimSuffix(name, path.Ext(name)))
	}
	files, err := proofmodel.Emit(d, c, g.prover, defs)
	if err != nil {
		return pyvalue.Obj("error", err.Error()), nil
	}
	answer := &pyvalue.Object{}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		answer.Set(name, files[name])
	}
	return pyvalue.Obj("files", answer), nil
}
