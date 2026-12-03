package checks

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// TypeValues is the tuple of the values of the type name of m's Types, as
// the walk enumerates them (spec.TypeValues): a KeyError when Types has
// not the type, a TypeError when it is an on_demand_record, which is not
// iterable.
func (m Module) TypeValues(name string) (*value.Value, *spec.Error) {
	d, ok := m.Types[name]
	if !ok {
		return nil, &spec.Error{Kind: spec.KeyError, Msg: name + " is no type of TYPES"}
	}
	if d.shape == onDemandRecord {
		return nil, &spec.Error{Kind: spec.TypeError, Msg: name + " is an on_demand_record, whose values are not listed"}
	}
	return value.Tuple(d.list()...), nil
}
