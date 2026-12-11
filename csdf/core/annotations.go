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
// says ({"independent": ...}, csdfirbmcshrink -por); nil when none says it. Two
// passes saying it are refused, as is an edge that is no index.
func (d *Diagram) Independent() (Independence, error) {
	out, err := saidOnce[Independence](d, "independent", "the independence")
	if err != nil {
		return nil, fmt.Errorf("core.Diagram.Independent: %w", err)
	}
	if out == nil {
		return nil, nil
	}
	return *out, nil
}

// Symmetry is what symmetry reduction renames a state by, as the pass
// csdfirbmcshrink -symmetry judged it: the groups of IDs of the symmetric types, each
// sorted; the names that may hold an ID, the fields of an instance that
// may, and the maps an ID indexes, each sorted.
type Symmetry struct {
	Groups [][]string `json:"groups"`
	Names  []string   `json:"names"`
	Fields []string   `json:"fields"`
	Maps   []string   `json:"maps"`
}

// Symmetry is the symmetry of d as the annotation of a pass says it
// ({"symmetry": ...}, csdfirbmcshrink -symmetry); nil when none says it. Two passes saying
// it are refused, as is a symmetry of no group.
func (d *Diagram) Symmetry() (*Symmetry, error) {
	out, err := saidOnce[Symmetry](d, "symmetry", "the symmetry")
	if err != nil {
		return nil, fmt.Errorf("core.Diagram.Symmetry: %w", err)
	}
	if out != nil && len(out.Groups) == 0 {
		return nil, errors.New("core.Diagram.Symmetry: the symmetry names no group of IDs")
	}
	return out, nil
}

// saidOnce is what the annotation of a pass says by key, nil when none
// says it; two passes saying it are refused, naming what as what they say.
func saidOnce[T any](d *Diagram, key, what string) (*T, error) {
	var out *T
	var by string
	for _, pass := range slices.Sorted(maps.Keys(d.Annotations)) {
		var doc map[string]json.RawMessage
		if err := json.Unmarshal(d.Annotations[pass], &doc); err != nil {
			return nil, fmt.Errorf("the annotation %s: %w", pass, err)
		}
		raw, ok := doc[key]
		if !ok || string(raw) == "null" {
			continue
		}
		if out != nil {
			return nil, fmt.Errorf("the annotations %s and %s both say %s", by, pass, what)
		}
		var said T
		if err := json.Unmarshal(raw, &said); err != nil {
			return nil, fmt.Errorf("the annotation %s: %w", pass, err)
		}
		out, by = &said, pass
	}
	return out, nil
}

// Annotate is the diagram's JSON raw with the keys of body written into
// the annotation of the pass named pass ({"annotations": {PASS: {KEY:
// VALUE, ...}}}), replacing those it had and keeping its others, every
// other part of raw, numbers included, written as it is read: how a pass
// records what it did, each of its reductions under its own key, which
// Removed, Independent and Symmetry read.
func Annotate(source io.Reader, pass string, body map[string]any) ([]byte, error) {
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
	own := map[string]any{}
	if a, ok := annotations[pass]; ok {
		if own, ok = a.(map[string]any); !ok {
			return nil, fmt.Errorf("core.Annotate: the annotation %s is not an object", pass)
		}
	}
	maps.Copy(own, body)
	annotations[pass] = own
	tree["annotations"] = annotations
	return json.Marshal(tree)
}
