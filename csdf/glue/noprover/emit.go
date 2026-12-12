package noprover

import (
	"fmt"
	"maps"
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
// writes it in the request's theory, proofmodel.ModelTheory when it names
// none, importing the glue's DEFS; what Emit refuses is an error answered.
func (g *Glue) emit(r *pyvalue.Object) (*pyvalue.Object, error) {
	diagram, err := pyprotocol.Field(r, "diagram")
	if err != nil {
		return nil, err
	}
	data, err := pyprotocol.Field(r, "checks")
	if err != nil {
		return nil, err
	}
	d, err := readDiagram(diagram)
	if err != nil {
		return pyvalue.Obj("error", err.Error()), nil
	}
	c, err := checks.ReadData(strings.NewReader(pyvalue.Dumps(data)))
	if err != nil {
		return pyvalue.Obj("error", err.Error()), nil
	}
	theory, err := pyprotocol.OptionalString(r, "theory", proofmodel.ModelTheory)
	if err != nil {
		return nil, err
	}
	return pyprotocol.FilesAnswer(proofmodel.Emit(d, theory, c, proofmodel.Prover(g.prover), slices.Collect(maps.Keys(g.files))))
}

// obligation answers the theorems of the request's kind, in its mode for
// a refinement, over the models of its diagrams with the checks data
// (docs/PROOF_MODEL.md, Obligations) as proofmodel.Obligation writes them;
// what Obligation refuses is an error answered.
func (g *Glue) obligation(r *pyvalue.Object) (*pyvalue.Object, error) {
	kind, err := pyprotocol.Field(r, "kind")
	if err != nil {
		return nil, err
	}
	diagrams, err := pyprotocol.Field(r, "diagrams")
	if err != nil {
		return nil, err
	}
	data, err := pyprotocol.Field(r, "checks")
	if err != nil {
		return nil, err
	}
	k, ok := kind.(string)
	list, isList := diagrams.(pyvalue.List)
	if !ok || !isList {
		return nil, fmt.Errorf("malformed request: %s", pyvalue.Dumps(r))
	}
	ds := make([]*core.Diagram, len(list))
	for i, diagram := range list {
		if ds[i], err = readDiagram(diagram); err != nil {
			return pyvalue.Obj("error", err.Error()), nil
		}
	}
	c, err := checks.ReadData(strings.NewReader(pyvalue.Dumps(data)))
	if err != nil {
		return pyvalue.Obj("error", err.Error()), nil
	}
	mode, err := pyprotocol.OptionalString(r, "mode", "")
	if err != nil {
		return nil, err
	}
	return pyprotocol.FilesAnswer(proofmodel.Obligation(proofmodel.Kind(k), proofmodel.Mode(mode), ds, c, proofmodel.Prover(g.prover), slices.Collect(maps.Keys(g.files))))
}

func readDiagram(diagram any) (*core.Diagram, error) {
	return core.ReadDiagram(strings.NewReader(pyvalue.Dumps(diagram)))
}
