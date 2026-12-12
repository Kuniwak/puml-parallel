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
	d, err := readDiagram(diagram)
	if err != nil {
		return pyvalue.Obj("error", err.Error()), nil
	}
	c, err := checks.ReadData(strings.NewReader(pyvalue.Dumps(data)))
	if err != nil {
		return pyvalue.Obj("error", err.Error()), nil
	}
	return filesAnswer(proofmodel.Emit(d, proofmodel.ModelTheory, c, proofmodel.Prover(g.prover), slices.Collect(maps.Keys(g.files))))
}

// obligation answers the theorem of the request's kind over the models of
// its diagrams with the checks data (docs/PROOF_MODEL.md, Obligations) as
// proofmodel.Obligation writes it; what Obligation refuses is an error
// answered.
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
	return filesAnswer(proofmodel.Obligation(proofmodel.Kind(k), "", ds, c, proofmodel.Prover(g.prover), slices.Collect(maps.Keys(g.files))))
}

func readDiagram(diagram any) (*core.Diagram, error) {
	return core.ReadDiagram(strings.NewReader(pyvalue.Dumps(diagram)))
}

// filesAnswer is the answer of files by name, or of the error err.
func filesAnswer(files map[string]string, err error) (*pyvalue.Object, error) {
	if err != nil {
		return pyvalue.Obj("error", err.Error()), nil
	}
	answer := &pyvalue.Object{}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		answer.Set(name, files[name])
	}
	return pyvalue.Obj("files", answer), nil
}
