package explore

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

// PORAnnotation is the name of the annotation Independence writes
// (core.Diagram.Annotations): {"independent": {CONTROL STATE: {MAP:
// {EDGE INDEX: KEY FIELD}}}}, the maps whose instances move independently
// in each control state, each with the edges that move an instance of it,
// by their index among the diagram's edges, and the received field whose
// instance each moves; a control state with none is left out.
const PORAnnotation = "csdfirpor"

// Independence is the diagram's JSON raw, as csdfpromote -format json
// prints it, annotated by PORAnnotation with the independence of the
// partial-order reduction of the checks data checks (partialOrder), the
// pass csdfirpor: what a driver's --por reads ahead of the walk, leaving
// to the driver the grouping of a state's transitions by instance, the
// choice of one group and the proviso of a cycle. Every other part of raw,
// a key this release does not read among them, is written as it is read.
func Independence(raw []byte, checks glue.Checks) ([]byte, error) {
	out, err := independence(raw, checks)
	if err != nil {
		return nil, fmt.Errorf("explore.Independence: %w", err)
	}
	return out, nil
}

func independence(raw []byte, checks glue.Checks) ([]byte, error) {
	d, err := core.UnmarshalDiagram(raw)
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
	table := map[string]map[string]map[string]string{}
	for g, maps := range po.independent {
		if len(maps) == 0 {
			continue
		}
		table[g] = map[string]map[string]string{}
		for x, keys := range maps {
			byEdge := map[string]string{}
			for i, k := range keys {
				byEdge[strconv.Itoa(i)] = k
			}
			table[g][x] = byEdge
		}
	}
	var tree map[string]any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&tree); err != nil {
		return nil, err
	}
	annotations := map[string]any{}
	if a, ok := tree["annotations"]; ok {
		if annotations, ok = a.(map[string]any); !ok {
			return nil, errors.New("the annotations are not an object")
		}
	}
	annotations[PORAnnotation] = map[string]any{"independent": table}
	tree["annotations"] = annotations
	return json.Marshal(tree)
}
