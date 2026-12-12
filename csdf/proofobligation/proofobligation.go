// Package proofobligation asks a proof glue for the files of an obligation
// over the proof model (docs/PROOF_MODEL.md, Tools).
package proofobligation

import (
	"encoding/json"
	"fmt"
	"maps"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/Kuniwak/puml-parallel/v14/csdf/proofmodel"
)

// Files are the files of the obligation of kind, in mode for a refinement,
// over ds, one diagram for each of proofmodel.Theories(kind), with the
// checks data checks, by path, as the proof glue c answers them: the model
// emit writes of each diagram in its theory and the theorems and the file
// building them (obligation). DEFS is the caller's, as c answered defs. A
// glue not providing emit, another number of diagrams and an error the
// glue answers are errors.
func Files(c *protocol.Client, kind proofmodel.Kind, mode proofmodel.Mode, ds []*core.Diagram, checks []byte) (map[string][]byte, error) {
	if err := c.RequireServices("emit"); err != nil {
		return nil, err
	}
	theories := proofmodel.Theories(kind)
	if len(ds) != len(theories) {
		return nil, fmt.Errorf("an obligation of %s takes %d diagram(s), not %d", kind, len(theories), len(ds))
	}
	files := map[string][]byte{}
	diagrams := make([][]byte, len(ds))
	for i, d := range ds {
		doc, err := core.DiagramDocOf(d)
		if err != nil {
			return nil, err
		}
		if diagrams[i], err = json.Marshal(doc); err != nil {
			return nil, err
		}
		emitted, err := c.Emit(diagrams[i], checks, theories[i])
		if err != nil {
			return nil, err
		}
		maps.Copy(files, emitted)
	}
	theorem, err := c.Obligation(protocol.ObligationRequest{Kind: string(kind), Mode: string(mode), Diagrams: diagrams, Checks: checks})
	if err != nil {
		return nil, err
	}
	maps.Copy(files, theorem)
	return files, nil
}
