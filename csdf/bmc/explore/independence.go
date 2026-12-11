package explore

import (
	"bytes"
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
)

// Independence is the diagram's JSON raw, as csdfpromote -format json
// prints it, annotated by Annotation with the independence of the
// partial-order reduction of the checks data checks (partialOrder), the
// pass csdfirbmcshrink -por: what a driver's --por reads ahead of the walk, leaving
// to the driver the grouping of a state's transitions by instance, the
// choice of one group and the proviso of a cycle. Every other part of raw,
// a key this release does not read among them, is written as it is read.
func Independence(source io.Reader, checks protocol.Checks) ([]byte, error) {
	raw, err := io.ReadAll(source)
	if err != nil {
		return nil, fmt.Errorf("explore.Independence: %w", err)
	}
	out, err := independence(raw, checks)
	if err != nil {
		return nil, fmt.Errorf("explore.Independence: %w", err)
	}
	return out, nil
}

func independence(raw []byte, checks protocol.Checks) ([]byte, error) {
	d, err := core.ReadDiagram(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	m, err := LoadDiagram(d)
	if err != nil {
		return nil, err
	}
	po, err := newPartialOrder(m, checks)
	if err != nil {
		return nil, err
	}
	table := core.Independence{}
	for g, maps := range po.independent {
		if len(maps) > 0 {
			table[g] = maps
		}
	}
	return core.Annotate(bytes.NewReader(raw), Annotation, map[string]any{"independent": table})
}
