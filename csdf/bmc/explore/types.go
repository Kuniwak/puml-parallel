package explore

import (
	"errors"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

// anyType is the type that constrains nothing.
const anyType = "any"

// errAnyType is a value of the type any ranged over.
var errAnyType = errors.New("the type any constrains nothing and has no values to range over; let a clause give the value (@eq(n', 0)), or declare a type that TYPES gives")

// UnlistableError is the values of an on_demand_record ranged over, which
// are never listed.
type UnlistableError struct{ Type string }

func (e *UnlistableError) Error() string {
	return fmt.Sprintf("%s is an on_demand_record, whose records are made from their parts and never listed; let an equality of the guard or of the post determine the value, or each of its parts", e.Type)
}

// typeSet is the types of TYPES; wide takes each type that is or is built
// of a sample with the values beyond it.
type typeSet struct {
	types map[string]glue.Type
	wide  bool
}

// domain is the domain of the type t; ok is false when TYPES has no t.
func (ts typeSet) domain(t string) (glue.Domain, bool) {
	ty, ok := ts.types[t]
	if !ok {
		return glue.Domain{}, false
	}
	if ts.wide && ty.Wider != nil {
		return *ty.Wider, true
	}
	return ty.Domain, true
}

// carrier is the values of the type t, which a variable, a field or an ∃
// of the type ranges over.
func (ts typeSet) carrier(t string) ([]*value.Value, error) {
	if t == anyType {
		return nil, errAnyType
	}
	d, ok := ts.domain(t)
	if !ok {
		return nil, errNoType(t)
	}
	if d.Values == nil {
		return nil, &UnlistableError{Type: t}
	}
	return *d.Values, nil
}

// isSample says whether the type t is or is built of a sample.
func (ts typeSet) isSample(t string) bool {
	ty, ok := ts.types[t]
	return ok && ty.Wider != nil
}

// builtOfSample says whether the type t is or is built of a sample by its
// own domain, whatever its wider domain says: a value beyond a sample in
// the domain or in that of a part (csdfbmc/values.py, samples_in).
func (ts typeSet) builtOfSample(t string) bool {
	ty, ok := ts.types[t]
	return ok && (ty.Wider != nil || domainOfSample(ty.Domain))
}

func domainOfSample(d glue.Domain) bool {
	if d.Beyond != nil {
		return true
	}
	for _, parts := range []map[string]glue.Domain{d.Record, d.OnDemandRecord} {
		for _, p := range parts {
			if domainOfSample(p) {
				return true
			}
		}
	}
	return false
}

// hasSamples says whether a type is or is built of a sample.
func (ts typeSet) hasSamples() bool {
	for _, ty := range ts.types {
		if ty.Wider != nil {
			return true
		}
	}
	return false
}

// recordParts are the parts of a type of records, in order, with the
// domain of each; ok is false for another type.
func recordParts(d glue.Domain) (names []string, parts map[string]glue.Domain, ok bool) {
	if d.Record != nil {
		return d.Parts, d.Record, true
	}
	if d.OnDemandRecord != nil {
		return d.Parts, d.OnDemandRecord, true
	}
	return nil, nil, false
}

// listable says whether the values of d may be listed.
func listable(d glue.Domain) bool { return d.Values != nil }

// isValueOf says whether v is one of the values of d; a type of records
// tells it by its parts.
func isValueOf(d glue.Domain, v *value.Value) bool {
	if names, parts, ok := recordParts(d); ok {
		if v.Kind() != value.KindMap || v.Len() != len(names) {
			return false
		}
		for _, n := range names {
			x, ok := v.Get(value.String(n))
			if !ok || !isValueOf(parts[n], x) {
				return false
			}
		}
		return true
	}
	if d.Values == nil {
		return false
	}
	for _, x := range *d.Values {
		if value.Equal(x, v) {
			return true
		}
	}
	return false
}
