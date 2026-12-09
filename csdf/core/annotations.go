package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
)

// Removed are the variables each pass removed from d, by the pass's name,
// as its annotation says ({"removed": [...]}); an annotation saying
// another thing is no pass's removal. nil when none says it.
func (d *Diagram) Removed() (map[string][]string, error) {
	var out map[string][]string
	for pass, raw := range d.Annotations {
		var doc struct {
			Removed *[]string `json:"removed"`
		}
		if err := json.Unmarshal(raw, &doc); err != nil {
			return nil, fmt.Errorf("core.Diagram.Removed: the annotation %s: %w", pass, err)
		}
		if doc.Removed == nil {
			continue
		}
		if out == nil {
			out = map[string][]string{}
		}
		out[pass] = *doc.Removed
	}
	return out, nil
}

// Independence is, by control state, the maps whose instances move
// independently there, each with the edges that move one, by their index
// among the diagram's edges, and the received field naming the instance
// each moves: control state -> map -> edge index -> field.
type Independence map[string]map[string]map[int]string

// Independent are the maps whose instances move independently in each
// control state of d, each with the edges that move one, by their index,
// and the received field naming the instance, as the annotation of a pass
// says ({"independent": ...}, csdfirpor); nil when none says it. Two
// passes saying it are refused, as is an edge that is no index.
func (d *Diagram) Independent() (Independence, error) {
	var out Independence
	var by string
	for _, pass := range slices.Sorted(maps.Keys(d.Annotations)) {
		raw := d.Annotations[pass]
		var doc struct {
			Independent *Independence `json:"independent"`
		}
		if err := json.Unmarshal(raw, &doc); err != nil {
			return nil, fmt.Errorf("core.Diagram.Independent: the annotation %s: %w", pass, err)
		}
		if doc.Independent == nil {
			continue
		}
		if out != nil {
			return nil, fmt.Errorf("core.Diagram.Independent: the annotations %s and %s both say the independence", by, pass)
		}
		out, by = *doc.Independent, pass
	}
	return out, nil
}

// Annotate is the diagram's JSON raw with body as the annotation of the
// pass named pass, written among its annotations ({"annotations": {PASS:
// BODY}}), replacing that pass's own, every other part of raw, numbers
// included, written as it is read: how a pass over CSDF-IR records what
// it did, which Removed and Independent read.
func Annotate(source io.Reader, pass string, body any) ([]byte, error) {
	raw, err := io.ReadAll(source)
	if err != nil {
		return nil, fmt.Errorf("core.Annotate: %w", err)
	}
	var tree map[string]any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&tree); err != nil {
		return nil, fmt.Errorf("core.Annotate: %w", err)
	}
	annotations := map[string]any{}
	if a, ok := tree["annotations"]; ok {
		if annotations, ok = a.(map[string]any); !ok {
			return nil, errors.New("core.Annotate: the annotations are not an object")
		}
	}
	annotations[pass] = body
	tree["annotations"] = annotations
	return json.Marshal(tree)
}
