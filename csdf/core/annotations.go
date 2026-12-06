package core

import (
	"encoding/json"
	"fmt"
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
