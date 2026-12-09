package checks

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// TypeList is what TypeValues gives of a type: the tuple of its values,
// or the Error it raises.
type TypeList struct {
	Values *value.Value
	Err    *spec.Error
}

// TypeLists are what TypeValues gives of each type of m's Types, by name:
// what the generated package of types of a model holds
// (docs/GO_GLUE.md, TypeValues).
func (m Module) TypeLists() map[string]TypeList {
	out := make(map[string]TypeList, len(m.Types))
	for name := range m.Types {
		vs, err := m.TypeValues(name)
		out[name] = TypeList{Values: vs, Err: err}
	}
	return out
}

// typeListWire is a TypeList in JSON: the values in the evaluator
// protocol's encoding, or the error by the name of its kind.
type typeListWire struct {
	Values json.RawMessage `json:"values,omitempty"`
	Kind   string          `json:"kind,omitempty"`
	Msg    string          `json:"msg,omitempty"`
}

// WriteTypeLists writes ls to w in JSON, which ReadTypeLists reads: how a
// checks module written in Go gives its types to the compiler, which
// cannot read them of its source.
func WriteTypeLists(w io.Writer, ls map[string]TypeList) error {
	out := make(map[string]typeListWire, len(ls))
	for name, l := range ls {
		if l.Err != nil {
			out[name] = typeListWire{Kind: l.Err.Kind.String(), Msg: l.Err.Msg}
			continue
		}
		bs, err := value.ToWire(l.Values)
		if err != nil {
			return fmt.Errorf("checks.WriteTypeLists: the type %s: %w", name, err)
		}
		out[name] = typeListWire{Values: bs}
	}
	return json.NewEncoder(w).Encode(out)
}

// ReadTypeLists reads what WriteTypeLists writes.
func ReadTypeLists(source io.Reader) (map[string]TypeList, error) {
	data, err := io.ReadAll(source)
	if err != nil {
		return nil, fmt.Errorf("checks.ReadTypeLists: %w", err)
	}
	var in map[string]typeListWire
	if err := json.Unmarshal(data, &in); err != nil {
		return nil, fmt.Errorf("checks.ReadTypeLists: %w", err)
	}
	out := make(map[string]TypeList, len(in))
	for name, w := range in {
		if w.Values == nil {
			kind, ok := spec.KindNamed(w.Kind)
			if !ok {
				return nil, fmt.Errorf("checks.ReadTypeLists: the type %s: no kind of error %q", name, w.Kind)
			}
			out[name] = TypeList{Err: &spec.Error{Kind: kind, Msg: w.Msg}}
			continue
		}
		v, err := value.FromWire(w.Values)
		if err != nil {
			return nil, fmt.Errorf("checks.ReadTypeLists: the type %s: %w", name, err)
		}
		out[name] = TypeList{Values: v}
	}
	return out, nil
}
