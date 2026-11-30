package explore

import (
	"iter"

	"github.com/Kuniwak/puml-parallel/v9/csdf/bmc/value"
)

// product is every choice of one value of each of levels, the first level
// outermost, as itertools.product gives them; the slice it yields is
// reused, so a caller keeping a choice clones it.
func product(levels [][]*value.Value) iter.Seq[[]*value.Value] {
	return func(yield func([]*value.Value) bool) {
		for _, l := range levels {
			if len(l) == 0 {
				return
			}
		}
		at := make([]int, len(levels))
		choice := make([]*value.Value, len(levels))
		for {
			for i, j := range at {
				choice[i] = levels[i][j]
			}
			if !yield(choice) {
				return
			}
			i := len(levels) - 1
			for ; i >= 0; i-- {
				at[i]++
				if at[i] < len(levels[i]) {
					break
				}
				at[i] = 0
			}
			if i < 0 {
				return
			}
		}
	}
}
