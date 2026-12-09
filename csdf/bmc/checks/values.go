package checks

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// ErrNotListed is the values asked of an on_demand_record, whose records
// are made from their parts and never listed.
var ErrNotListed = errors.New("an on_demand_record, whose values are never listed")

// Values are the values of the type name of m's Types as the walk
// enumerates them: its sample where it is or is built of one, and, wide,
// with the values beyond the sample. Of an on_demand_record it is
// ErrNotListed, and of no type of Types the error NoType gives.
func (m Module) Values(name string, wide bool) ([]*value.Value, error) {
	d, ok := m.Types[name]
	if !ok {
		return nil, NoType(name)
	}
	if d.shape == onDemandRecord {
		return nil, fmt.Errorf("%s: %w", name, ErrNotListed)
	}
	if wide {
		d = d.widened()
	}
	return d.list(), nil
}

// Sampled says whether a type of m's Types is or is built of a sample,
// so that a value beyond it may enable a step the sample does not.
func (m Module) Sampled() bool {
	for _, d := range m.Types {
		if d.hasSample() {
			return true
		}
	}
	return false
}

// Needs are the functions m's Environment declares and those of them it
// leaves to --env, each sorted.
func (m Module) Needs() (declared, left []string) {
	declared = slices.Sorted(maps.Keys(m.Environment))
	for _, n := range declared {
		if m.Environment[n].leave {
			left = append(left, n)
		}
	}
	return declared, left
}
