package bmcir

import (
	"fmt"
	"maps"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// Fit says why the checks data does not fit d's signature: a ghost's
// update on an event that is neither a channel of d nor tau, which no step
// would take.
func Fit(d *core.Diagram, data *checks.Data) error {
	for _, g := range data.Ghosts {
		for _, ev := range slices.Sorted(maps.Keys(g.Updates)) {
			if !slices.Contains(d.VisibleChannels(), ev) && ev != core.Tau {
				return fmt.Errorf("the update of the ghost %s on %s: the diagram has no channel %s", g.Name, ev, ev)
			}
		}
	}
	return nil
}
