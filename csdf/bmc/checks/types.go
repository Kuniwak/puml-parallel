package checks

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/spec"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// TypeValues is the tuple of the values of the type name of m's Types, as
// the walk enumerates them (TypeValuesOf): a
// KeyError when Types has not the type, a TypeError when it is an
// on_demand_record, which is not iterable.
func (m Module) TypeValues(name string) (*value.Value, *spec.Error) {
	d, ok := m.Types[name]
	if !ok {
		return nil, NoType(name)
	}
	return typeValues(name, d)
}

// TypeValuesOf is the tuple of the values of d, the domain of the type
// name, as the walk enumerates them; it panics with the TypeError of an
// on_demand_record. The generated TypeValues of the definitions calls it
// of the domain the definitions' function of the type gives
// (docs/glues/go.md, TypeValues).
func TypeValuesOf(name string, d Domain) *value.Value {
	vs, err := typeValues(name, d)
	if err != nil {
		panic(err)
	}
	return vs
}

func typeValues(name string, d Domain) (*value.Value, *spec.Error) {
	if d.shape == onDemandRecord {
		return nil, &spec.Error{Kind: spec.TypeError, Msg: name + " is an on_demand_record, whose values are not listed"}
	}
	return value.Tuple(d.list()...), nil
}

// NoType is the KeyError TypeValues raises of name, no type of the checks.
func NoType(name string) *spec.Error {
	return &spec.Error{Kind: spec.KeyError, Msg: name + " is no type of the checks"}
}
