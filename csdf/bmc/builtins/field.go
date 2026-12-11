package builtins

import (
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// Observed is what a clause may read of the instances of a family of
// promotion: by each of its states, the fields an instance there holds
// that the family observes.
type Observed map[string][]string

// Field is the field name of r, the walk of csdf/bmc/explore and an
// emitted model reading it alike, family what the family of r's state
// observes, nil when r is no instance of a family. Of an instance, the
// field its state observes; missing (ok false), as an entry a map has
// not, when another state of its family observes it; an error when none
// does or the instance lacks it. Of a map, the value of the key name, an
// error when it has none; of another value, an error.
func Field(r *value.Value, name string, family Observed) (*value.Value, bool, error) {
	fields := r
	if r.Kind() == value.KindRec {
		fields = r.Fields()
		if family != nil && !slices.Contains(family[r.State()], name) {
			for _, fs := range family {
				if slices.Contains(fs, name) {
					return nil, false, nil
				}
			}
			return nil, false, fmt.Errorf("%v has no field %s: no state of its family observes it", r, name)
		}
	}
	if fields.Kind() != value.KindMap {
		return nil, false, fmt.Errorf("%v has no field %s", r, name)
	}
	v, ok := fields.GetString(name)
	if !ok {
		return nil, false, fmt.Errorf("%v has no field %s", r, name)
	}
	return v, true, nil
}
