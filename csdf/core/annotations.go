package core

import (
	"encoding/json"
	"fmt"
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
